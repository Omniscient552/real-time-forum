package http

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Вставляет ID пользователя в контекст
func AuthMiddleware(db *sql.DB, cookieName string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(cookieName)
		if errors.Is(err, http.ErrNoCookie) || cookie.Value == "" {
			utils.WriteJSONError(w, http.StatusUnauthorized, "no session cookie")
			return
		}

		sr := repos.NewSessionsRepo(db)

		userID, err := sr.GetUserIDBySession(cookie.Value)
		if err != nil {
			utils.WriteJSONError(w, http.StatusUnauthorized, err.Error())
			return
		}

		ctx := context.WithValue(r.Context(), models.UserIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

// --------------------------------------------------------------------|
