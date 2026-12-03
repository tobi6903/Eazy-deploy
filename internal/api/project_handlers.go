package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/tobi6903/Eazy-deploy/internal/db"
	"github.com/tobi6903/Eazy-deploy/internal/models"
	"github.com/tobi6903/Eazy-deploy/internal/pipeline"
	"github.com/tobi6903/Eazy-deploy/internal/proxy"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CreateProjectPayload struct {
	Name          string `json:"name"`
	RepositoryURL string `json:"repository_url"`
}

func HandleCreateProject(w http.ResponseWriter, r *http.Request) {
	var payload CreateProjectPayload

	if err := ReadJSON(r, &payload); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	name, err := normalizeProjectName(payload.Name)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	userId := GetUserID(r)

	secret, err := newWebhookSecret()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to create project")
		return
	}

	project := models.Project{
		UserID:        userId,
		Name:          name,
		RepositoryURL: payload.RepositoryURL,
		Status:        "cloning",
		WebhookSecret: secret,
	}

	// The unique index on lower(name) decides the winner, so concurrent requests cannot both succeed.
	if err := db.DB.Create(&project).Error; err != nil {
		if isUniqueViolation(err) {
			WriteError(w, http.StatusConflict, takenNameMessage)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Failed to create project")
		return
	}

	go pipeline.InspectRepository(project)

	WriteJSON(w, http.StatusCreated, project)
}

func HandleGetProjects(w http.ResponseWriter, r *http.Request) {
	userId := GetUserID(r)
	if userId == "" {
		WriteError(w, http.StatusBadRequest, "User ID is required")
		return
	}
	var projects []models.Project
	if err := db.DB.Find(&projects, "user_id = ?", userId).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to get projects")
		return
	}

	WriteJSON(w, http.StatusOK, projects)
}

func HandleGetProject(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	if projectID == "" {
		WriteError(w, http.StatusBadRequest, "Project ID is required")
		return
	}

	project, ok := findOwnedProject(projectID, GetUserID(r), "Deployments")
	if !ok {
		WriteError(w, http.StatusNotFound, "Project not found")
		return
	}

	WriteJSON(w, http.StatusOK, project)
}

func HandleDeleteProject(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	if projectID == "" {
		WriteError(w, http.StatusBadRequest, "Project ID is required")
		return
	}

	project, ok := findOwnedProject(projectID, GetUserID(r))
	if !ok {
		WriteError(w, http.StatusNotFound, "Project not found")
		return
	}

	deleted, replicas, err := deleteProjectRecords(project.ID)
	if err != nil {
		slog.Error("failed to delete project", "project_id", project.ID, "error", err)
		WriteError(w, http.StatusInternalServerError, "Failed to delete project")
		return
	}

	// Drop the route first: the name is free to be reused from this point.
	proxy.CacheManager.Invalidate(deleted.Name)
	pipeline.RemoveReplicaContainers(replicas)

	WriteJSON(w, http.StatusOK, nil)
}

// deleteProjectRecords deletes a project and returns the replicas it had, so
// their containers can be removed. Locking the project row blocks new replicas
// from being added until the delete commits.
func deleteProjectRecords(projectID string) (models.Project, []models.Replica, error) {
	var project models.Project
	var replicas []models.Replica

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&project, "id = ?", projectID).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Returning{}).Where("project_id = ?", projectID).Delete(&replicas).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Project{}, "id = ?", projectID).Error
	})

	return project, replicas, err
}

type UpdateDomainPayload struct {
	Name string `json:"name"`
}

func HandleDomainNameUpdate(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	if projectID == "" {
		WriteError(w, http.StatusBadRequest, "Project ID is required")
		return
	}

	var payload UpdateDomainPayload
	if err := ReadJSON(r, &payload); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	project, ok := findOwnedProject(projectID, GetUserID(r))
	if !ok {
		WriteError(w, http.StatusNotFound, "Project not found")
		return
	}

	newName, err := normalizeProjectName(payload.Name)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var count int64
	db.DB.Model(&models.Project{}).Where("lower(name) = ?", newName).Count(&count)
	if count > 0 {
		WriteError(w, http.StatusConflict, takenNameMessage)
		return
	}

	oldName := project.Name

	baseDomain := os.Getenv("BASE_DOMAIN")
	var newProductionURL string
	if baseDomain != "" {
		protocol := os.Getenv("BASE_DOMAIN_PROTOCOL")
		if protocol == "" {
			protocol = "https"
		}
		newProductionURL = fmt.Sprintf("%s://%s.%s", protocol, newName, baseDomain)
	}

	if err := db.DB.Model(&project).Updates(map[string]interface{}{
		"name":           newName,
		"production_url": newProductionURL,
	}).Error; err != nil {
		if isUniqueViolation(err) {
			WriteError(w, http.StatusConflict, takenNameMessage)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Failed to update project name")
		return
	}

	proxy.CacheManager.Invalidate(oldName)

	if project.ActiveDeploymentID != nil && *project.ActiveDeploymentID != "" {
		activeDepID := *project.ActiveDeploymentID
		var storagePrefix string
		var replicas []models.Replica

		if project.ProjectType == "static" {
			storagePrefix = fmt.Sprintf("projects/%s/%s", project.ID, activeDepID)
		} else if project.ProjectType == "docker" {

			db.DB.Where("deployment_id = ? AND status = ?", activeDepID, "healthy").Find(&replicas)
		}

		proxy.CacheManager.WarmCache(newName, activeDepID, project.ProjectType, storagePrefix, replicas)
	}

	response := map[string]string{
		"message":        "Project name updated successfully",
		"production_url": newProductionURL,
	}
	WriteJSON(w, http.StatusOK, response)
}
