package api

import (
	"net/http"
	"strings"

	"github.com/tobi6903/Eazy-deploy/internal/db"
	"github.com/tobi6903/Eazy-deploy/internal/models"
	"github.com/tobi6903/Eazy-deploy/internal/proxy"
)

type CustomDomainPayload struct {
	CustomDomain string `json:"custom_domain"`
}

func HandleUpdateCustomDomain(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	var payload CustomDomainPayload
	if err := ReadJSON(r, &payload); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	domain := strings.ToLower(strings.TrimSpace(payload.CustomDomain))

	project, ok := findOwnedProject(projectID, GetUserID(r))
	if !ok {
		WriteError(w, http.StatusNotFound, "Project not found")
		return
	}

	// Store NULL for "no domain": the unique index would allow only one empty string.
	var value *string
	if domain != "" {
		value = &domain
	}

	if err := db.DB.Model(&project).Update("custom_domain", value).Error; err != nil {
		if isUniqueViolation(err) {
			WriteError(w, http.StatusConflict, "That domain is already linked to another project")
			return
		}
		WriteError(w, http.StatusInternalServerError, "Failed to update custom domain")
		return
	}

	response := map[string]string{
		"message":           "Custom domain updated successfully",
		"new_custom_domain": domain,
	}

	WriteJSON(w, http.StatusOK, response)
}

func HandleVerifyCustomDomain(w http.ResponseWriter, r *http.Request) {
	domain := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("domain")))
	if domain == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	baseDomain := proxy.BaseHost()

	if baseDomain != "" && strings.HasSuffix(domain, "."+baseDomain) {
		hostParts := strings.Split(domain, ".")
		if len(hostParts) < 2 {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		projectName := hostParts[0]

		var count int64
		db.DB.Model(&models.Project{}).Where("name = ?", projectName).Count(&count)
		if count > 0 {
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusForbidden)
		return
	}

	var count int64
	db.DB.Model(&models.Project{}).Where("custom_domain = ?", domain).Count(&count)
	if count > 0 {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.WriteHeader(http.StatusForbidden)
}
