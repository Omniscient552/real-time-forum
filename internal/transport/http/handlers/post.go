package handlers

import (
	"encoding/json"
	"net/http"

	"real-time-forum/internal/models"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

type PostData struct {
	Status string `json:"status"`
	PostID int    `json:"post_id"`
}

// --------------------------------------------------------------------|

// Обрабатывает POST метод для /api/posts
func (h *Handlers) CreatePost(w http.ResponseWriter, r *http.Request) {
	var post models.Post
	var ok bool

	post.User.ID, ok = getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	err := utils.ValidatePost(post)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.post.AddPost(post)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	data := PostData{
		Status: "Post created",
		PostID: id,
	}

	utils.RespondJSON(w, http.StatusCreated, data)
}

// --------------------------------------------------------------------|

// Обрабатывает GET метод для /api/posts
func (h *Handlers) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	posts, err := h.post.GetFeed(userID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, posts)
}

// --------------------------------------------------------------------|

// Обрабатывает GET метод для /api/posts/{post_id}
func (h *Handlers) GetPost(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	postID, err := getIDByRequest(r, postID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	post, err := h.post.GetPostDetails(postID, userID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = h.comment.FillCommentDetails(post, userID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, post)
}

// --------------------------------------------------------------------|

// Обрабатывает GET метод для /api/me/posts
func (h *Handlers) MePosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	posts, err := h.post.GetPostsByAuthor(userID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, posts)
}

// --------------------------------------------------------------------|

// Обрабатывает GET метод для /api/me/liked
func (h *Handlers) MePostsLiked(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	posts, err := h.post.GetLikedPosts(userID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, posts)
}

// --------------------------------------------------------------------|
