package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Обрабатывает POST для /api/posts/{post_id}/comments
func (h *Handlers) CreateComment(w http.ResponseWriter, r *http.Request) {
	var comment models.Comment
	var ok bool

	comment.User.ID, ok = getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	err := json.NewDecoder(r.Body).Decode(&comment)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	comment.PostID, err = getIDByRequest(r, postID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.comment.AddComment(comment)
	if errors.Is(err, errs.ErrPostNotFound) {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	} else if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, map[string]string{"status": "Comment created"})
}

// --------------------------------------------------------------------|
