package api

import (
	"net/http"

	"github.com/tobi6903/Eazy-deploy/internal/db"
	"github.com/tobi6903/Eazy-deploy/internal/models"
)

func HandleGetUser(w http.ResponseWriter, r *http.Request) {
	userId := GetUserID(r)
	if userId == "" {
		WriteError(w, http.StatusBadRequest, "User ID is required")
		return
	}
	var user models.User
	if err := db.DB.First(&user, "id = ?", userId).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to get user")
		return
	}

	WriteJSON(w, http.StatusOK, user)
}
