package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Обрабатывает POST метод для /api/register
func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = utils.ValidateUser(user)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.auth.RegisterUser(user)
	if errors.Is(err, errs.ErrNicknameExists) || errors.Is(err, errs.ErrEmailExists) {
		utils.WriteJSONError(w, http.StatusConflict, err.Error())
		return
	} else if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	utils.RespondJSON(w, http.StatusCreated, map[string]string{"status": "User created"})
}

// --------------------------------------------------------------------|

// Обрабатывает POST метод для /api/login
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var loginU models.LoginUser
	err := json.NewDecoder(r.Body).Decode(&loginU)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.DeleteCookieUser(w, h.cfg.Cookie.Name)

	ttl := time.Duration(h.cfg.Cookie.TTlHours)
	authU, err := h.auth.LoginUser(loginU, ttl)
	if errors.Is(err, errs.ErrWrongLoginData) || errors.Is(err, errs.ErrUserNotFound) {
		utils.WriteJSONError(w, http.StatusUnauthorized, errs.ErrWrongLoginData.Error())
		return
	} else if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	utils.SetCookieUser(w, h.cfg.Cookie.Name, authU.UUID, authU.ExpiresAt)

	utils.RespondJSON(w, http.StatusOK, authU)
}

// --------------------------------------------------------------------|

// Обрабатывает POST метод для /api/logout
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.cfg.Cookie.Name)
	if err != nil || cookie.Value == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.auth.LogoutUser(cookie.Value)
	if errors.Is(err, errs.ErrSessionNotFound) {
		utils.WriteJSONError(w, http.StatusUnauthorized, err.Error())
		return
	} else if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.DeleteCookieUser(w, h.cfg.Cookie.Name)

	utils.RespondJSON(w, http.StatusOK, nil)
}

// --------------------------------------------------------------------|

// Обрабатывает GET метод для /api/me
func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.cfg.Cookie.Name)
	if err != nil || cookie.Value == "" {
		utils.WriteJSONError(w, http.StatusUnauthorized, err.Error())
		return
	}

	user, err := h.auth.GetUserFromSession(cookie.Value)
	if errors.Is(err, errs.ErrUserNotFound) || errors.Is(err, errs.ErrSessionNotFound) || errors.Is(err, errs.ErrSessionExpired) {
		utils.WriteJSONError(w, http.StatusUnauthorized, err.Error())
		return
	} else if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, user)
}

// --------------------------------------------------------------------|
