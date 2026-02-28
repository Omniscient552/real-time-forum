package handlers

import (
	"net/http"
	"strconv"

	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Обрабатывает GET метод для /api/messages/{user_id}?offset=0
// Возвращает 10 сообщений между текущим пользователем и user_id
func (h *Handlers) GetMessageHistory(w http.ResponseWriter, r *http.Request) {
	currentUserID, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	// Получаем ID собеседника из URL
	otherUserID, err := getIDByRequest(r, "user_id")
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "Invalid user_id")
		return
	}

	// Получаем offset из query параметров
	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			utils.WriteJSONError(w, http.StatusBadRequest, "Invalid offset")
			return
		}
	}

	// Получаем сообщения
	messages, err := h.chat.GetMessages(currentUserID, otherUserID, offset)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, messages)
}

// --------------------------------------------------------------------|
