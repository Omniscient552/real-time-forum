package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Обрабатывает POST для /api/posts/{post_id}/reaction И для /api/comments/{comment_id}/reaction
func (h *Handlers) SetReaction(w http.ResponseWriter, r *http.Request) {
	var like models.Like
	var ok bool

	like.UserID, ok = getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	err := json.NewDecoder(r.Body).Decode(&like) // {"target_type": "post/comment", "reaction": "like/dislike"}
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	target := fmt.Sprintf("%s_id", like.TargetType)

	like.TargetID, err = getIDByRequest(r, target)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	switch like.Reaction {
	case "like":
		like.IsLike = true
		err = h.like.SetReaction(like)
		if errors.Is(err, errs.ErrPostNotFound) || errors.Is(err, errs.ErrCommentNotExist) {
			utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		} else if err != nil {
			utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	case "dislike":
		like.IsLike = false
		err = h.like.SetReaction(like)
		if errors.Is(err, errs.ErrPostNotFound) || errors.Is(err, errs.ErrCommentNotExist) {
			utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		} else if err != nil {
			utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	default:
		utils.WriteJSONError(w, http.StatusBadRequest, "wrong reaction")
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]string{"status": "The reaction is set"})
}

// --------------------------------------------------------------------|
