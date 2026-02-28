package handlers

import (
	"net/http"

	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Обработывает GET для /api/categories
func (h *Handlers) GetCategories(w http.ResponseWriter, r *http.Request) {
	_, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	categories, err := h.category.GetAllCategories()
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusOK, categories)
}

// --------------------------------------------------------------------|
