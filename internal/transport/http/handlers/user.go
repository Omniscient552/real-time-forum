package handlers

import (
	"net/http"

	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Обрабатывает GET метод для /api/users (список всех пользователей)
func (h *Handlers) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	users, err := h.user.GetAllUsers(userID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, users)
}

// --------------------------------------------------------------------|
