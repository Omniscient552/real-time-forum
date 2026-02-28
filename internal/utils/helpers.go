package utils

import (
	"encoding/json"
	"net/http"
	"time"
)

// --------------------------------------------------------------------|

// Устанавливает заголовок и записывает ошибки в JSON формат
func WriteJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(map[string]string{"error": msg})
	if err != nil {
		http.Error(w, "invalid json", http.StatusInternalServerError)
		return
	}
}

// --------------------------------------------------------------------|

// Устанавливает загаловок и ответ в JSON
func RespondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		http.Error(w, "invalid json", http.StatusInternalServerError)
		return
	}
}

// --------------------------------------------------------------------|

// Устанавливает куки
func SetCookieUser(w http.ResponseWriter, cookieName, uuid string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    uuid,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,                    // Доступ только через HTTP, защита от XSS
		SameSite: http.SameSiteStrictMode, // Защита от CSRF
	})
}

// --------------------------------------------------------------------|

// Удаляет куки
func DeleteCookieUser(w http.ResponseWriter, cookieName string) {
	http.SetCookie(w, &http.Cookie{
		Name:   cookieName,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}

// --------------------------------------------------------------------|
