package api_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tobi6903/Eazy-deploy/internal/api"
	"github.com/tobi6903/Eazy-deploy/internal/db"
	"github.com/tobi6903/Eazy-deploy/internal/models"
	"github.com/tobi6903/Eazy-deploy/internal/pipeline"
	"github.com/tobi6903/Eazy-deploy/internal/proxy"
	"github.com/tobi6903/Eazy-deploy/internal/testutils"
)

// fakeDocker puts a stand-in `docker` first on PATH and returns the commands it was called with.
func fakeDocker(t *testing.T, exitCode string) func() []string {
	t.Helper()
	dir := t.TempDir()
	logFile := filepath.Join(dir, "calls")
	script := "#!/bin/sh\necho \"$@\" >> '" + logFile + "'\nexit " + exitCode + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		out, err := os.ReadFile(logFile)
		if os.IsNotExist(err) {
			return nil
		}
		require.NoError(t, err)
		return strings.Split(strings.TrimSpace(string(out)), "\n")
	}
}

func seedRunningProject(t *testing.T, user models.User, name string, containers map[string]string) (models.Project, models.Deployment) {
	t.Helper()
	project := models.Project{UserID: user.ID, Name: name, RepositoryURL: "x", Status: "deployed"}
	require.NoError(t, db.DB.Create(&project).Error)
	deployment := models.Deployment{ProjectID: project.ID, CommitSHA: "abc", Status: "success"}
	require.NoError(t, db.DB.Create(&deployment).Error)
	require.NoError(t, db.DB.Model(&project).Update("active_deployment_id", deployment.ID).Error)
	for containerID, status := range containers {
		require.NoError(t, db.DB.Create(&models.Replica{
			ProjectID: project.ID, DeploymentID: deployment.ID, ContainerID: containerID,
			Status: status, InternalPort: 4000, LastCrashAt: time.Now(),
		}).Error)
	}
	return project, deployment
}

func callAs(user models.User, method string, body any, handler http.HandlerFunc, id string) *httptest.ResponseRecorder {
	req, rr := testutils.MakeJSONRequest(method, "/x", body)
	req.SetPathValue("id", id)
	req.AddCookie(testutils.GenerateTestToken(user.ID, user.Email))
	api.AuthMiddleware(handler).ServeHTTP(rr, req)
	return rr
}

func TestDeleteProjectCleansUp(t *testing.T) {
	testDB := testutils.SetupTestDB()
	defer testutils.TeardownTestDB()
	user := models.User{ID: "00000000-0000-0000-0000-0000000000d1", Email: "del@dploy.io", Password: "x"}
	require.NoError(t, testDB.Create(&user).Error)

	t.Run("removes only this project's containers and its route", func(t *testing.T) {
		calls := fakeDocker(t, "0")
		project, _ := seedRunningProject(t, user, "doomed", map[string]string{
			"c-healthy": "healthy", "c-starting": "starting", "c-draining": "draining",
			"c-crashed": "crashed", "c-failed": "failed", "pending-123": "starting",
		})
		seedRunningProject(t, user, "survivor", map[string]string{"c-survivor": "healthy"})
		_, err := proxy.CacheManager.GetRoute("doomed")
		require.NoError(t, err)

		rr := callAs(user, "DELETE", nil, api.HandleDeleteProject, project.ID)
		require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

		require.ElementsMatch(t, []string{
			"rm -f c-healthy", "rm -f c-starting", "rm -f c-draining", "rm -f c-crashed", "rm -f c-failed",
		}, calls())
		_, err = proxy.CacheManager.GetRoute("doomed")
		require.Error(t, err, "a deleted project must not stay routable from the cache")

		var replicas int64
		db.DB.Model(&models.Replica{}).Count(&replicas)
		require.EqualValues(t, 1, replicas)
	})

	t.Run("still deletes when docker fails", func(t *testing.T) {
		calls := fakeDocker(t, "1")
		project, _ := seedRunningProject(t, user, "stubborn", map[string]string{"c-a": "healthy", "c-b": "healthy"})

		rr := callAs(user, "DELETE", nil, api.HandleDeleteProject, project.ID)
		require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
		require.Len(t, calls(), 2, "one failure must not stop the others")
		require.Error(t, db.DB.First(&models.Project{}, "id = ?", project.ID).Error)
	})
}

func TestCustomDomain(t *testing.T) {
	testDB := testutils.SetupTestDB()
	defer testutils.TeardownTestDB()
	user := models.User{ID: "00000000-0000-0000-0000-0000000000e1", Email: "dom@dploy.io", Password: "x"}
	require.NoError(t, testDB.Create(&user).Error)
	first, _ := seedRunningProject(t, user, "first", nil)
	second, _ := seedRunningProject(t, user, "second", nil)

	set := func(p models.Project, domain string) *httptest.ResponseRecorder {
		return callAs(user, "PATCH", map[string]string{"custom_domain": domain}, api.HandleUpdateCustomDomain, p.ID)
	}
	stored := func(p models.Project) *string {
		var got models.Project
		require.NoError(t, db.DB.First(&got, "id = ?", p.ID).Error)
		return got.CustomDomain
	}

	t.Run("several projects can have no domain", func(t *testing.T) {
		for _, p := range []models.Project{first, second} {
			rr := set(p, "")
			require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
			require.Nil(t, stored(p))
		}
	})

	t.Run("a domain in use is a conflict", func(t *testing.T) {
		require.Equal(t, http.StatusOK, set(first, "shop.example.com").Code)
		rr := set(second, " Shop.Example.com ")
		require.Equal(t, http.StatusConflict, rr.Code, rr.Body.String())
		require.Nil(t, stored(second))
	})

	t.Run("clearing frees the domain for another project", func(t *testing.T) {
		require.Equal(t, http.StatusOK, set(first, "   ").Code)
		require.Nil(t, stored(first))
		require.Equal(t, http.StatusOK, set(second, "shop.example.com").Code)
		require.Equal(t, "shop.example.com", *stored(second))
	})
}

func TestAttachContainer(t *testing.T) {
	testDB := testutils.SetupTestDB()
	defer testutils.TeardownTestDB()
	user := models.User{ID: "00000000-0000-0000-0000-0000000000f1", Email: "att@dploy.io", Password: "x"}
	require.NoError(t, testDB.Create(&user).Error)
	project, _ := seedRunningProject(t, user, "attach", map[string]string{"pending-1": "starting"})

	var replica models.Replica
	require.NoError(t, db.DB.First(&replica, "project_id = ?", project.ID).Error)

	t.Run("records the container", func(t *testing.T) {
		calls := fakeDocker(t, "0")
		require.NoError(t, pipeline.AttachContainer(replica.ID, "c-new", 5000, ""))
		require.Empty(t, calls())

		var got models.Replica
		require.NoError(t, db.DB.First(&got, "id = ?", replica.ID).Error)
		require.Equal(t, "c-new", got.ContainerID)
		require.Equal(t, 5000, got.InternalPort)
		require.Equal(t, "starting", got.Status)
	})

	t.Run("removes a container that started after its project was deleted", func(t *testing.T) {
		calls := fakeDocker(t, "0")
		require.Equal(t, http.StatusOK, callAs(user, "DELETE", nil, api.HandleDeleteProject, project.ID).Code)

		err := pipeline.AttachContainer(replica.ID, "c-late", 5001, "starting")
		require.ErrorIs(t, err, pipeline.ErrReplicaGone)
		require.Equal(t, []string{"rm -f c-new", "rm -f c-late"}, calls())
	})
}
