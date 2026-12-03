package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tobi6903/Eazy-deploy/internal/api"
	"github.com/tobi6903/Eazy-deploy/internal/models"
	"github.com/tobi6903/Eazy-deploy/internal/testutils"
)

func TestProjectNamesAreGloballyUnique(t *testing.T) {
	testDB := testutils.SetupTestDB()
	defer testutils.TeardownTestDB()

	alice := models.User{ID: "00000000-0000-0000-0000-0000000000c1", Email: "alice@dploy.io", Password: "x"}
	bob := models.User{ID: "00000000-0000-0000-0000-0000000000c2", Email: "bob@dploy.io", Password: "x"}
	require.NoError(t, testDB.Create(&alice).Error)
	require.NoError(t, testDB.Create(&bob).Error)

	create := func(user models.User, name string) (int, map[string]any) {
		// An empty repository URL makes the background inspection fail fast without network access.
		req, rr := testutils.MakeJSONRequest("POST", "/api/projects", map[string]string{"name": name, "repository_url": ""})
		req.AddCookie(testutils.GenerateTestToken(user.ID, user.Email))
		api.AuthMiddleware(http.HandlerFunc(api.HandleCreateProject)).ServeHTTP(rr, req)
		var body map[string]any
		_ = json.NewDecoder(rr.Body).Decode(&body)
		return rr.Code, body
	}

	t.Run("another user cannot reuse a name", func(t *testing.T) {
		code, _ := create(alice, "shop")
		require.Equal(t, http.StatusCreated, code)

		for _, name := range []string{"shop", "SHOP", "  Shop  "} {
			code, body := create(bob, name)
			require.Equal(t, http.StatusConflict, code, "name %q", name)
			require.Equal(t, "Project name is already taken", body["error"])
		}

		code, _ = create(alice, "shop")
		require.Equal(t, http.StatusConflict, code)
	})

	t.Run("names are normalised to lowercase", func(t *testing.T) {
		code, body := create(alice, "  My-App ")
		require.Equal(t, http.StatusCreated, code)
		require.Equal(t, "my-app", body["Name"])
	})

	t.Run("names must be valid subdomain labels", func(t *testing.T) {
		for _, name := range []string{"", "   ", "Bad Name!.x", "a.b", "under_score", "-lead", "trail-", strings.Repeat("a", 64)} {
			code, _ := create(alice, name)
			require.Equal(t, http.StatusBadRequest, code, "name %q", name)
		}
		code, _ := create(alice, strings.Repeat("a", 63))
		require.Equal(t, http.StatusCreated, code)
	})

	t.Run("concurrent requests produce one winner", func(t *testing.T) {
		var wg sync.WaitGroup
		codes := make(chan int, 8)
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				code, _ := create([]models.User{alice, bob}[i%2], "race")
				codes <- code
			}()
		}
		wg.Wait()
		close(codes)
		got := map[int]int{}
		for c := range codes {
			got[c]++
		}
		require.Equal(t, map[int]int{http.StatusCreated: 1, http.StatusConflict: 7}, got)
	})

	t.Run("database rejects duplicates that bypass the API", func(t *testing.T) {
		err := testDB.Create(&models.Project{UserID: bob.ID, Name: "Shop", RepositoryURL: "x"}).Error
		require.Error(t, err)
	})

	t.Run("rename rejects invalid and taken names", func(t *testing.T) {
		_, body := create(bob, "bobs-app")
		id := body["ID"].(string)
		for name, want := range map[string]int{"shop": http.StatusConflict, "-lead": http.StatusBadRequest, strings.Repeat("a", 64): http.StatusBadRequest} {
			req, rr := testutils.MakeJSONRequest("PATCH", "/api/projects/x/name", map[string]string{"name": name})
			req.SetPathValue("id", id)
			req.AddCookie(testutils.GenerateTestToken(bob.ID, bob.Email))
			api.AuthMiddleware(http.HandlerFunc(api.HandleDomainNameUpdate)).ServeHTTP(rr, req)
			require.Equal(t, want, rr.Code, "name %q", name)
		}
	})
}
