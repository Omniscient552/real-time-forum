package repos

import (
	"database/sql"
	"fmt"
	"time"

	"real-time-forum/internal/errs"
)

// --------------------------------------------------------------------|

type SessionsRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создает новый SessionsRepo
func NewSessionsRepo(db *sql.DB) *SessionsRepo {
	return &SessionsRepo{db: db}
}

// --------------------------------------------------------------------|

// Создает новую сессию
func (sr *SessionsRepo) CreateSession(userID int, uuid string, expiresAt time.Time) error {
	_, err := sr.db.Exec(`
			INSERT INTO sessions (user_id, uuid, expires_at)
			VALUES (?, ?, ?)`, userID, uuid, expiresAt)
	if err != nil {
		return fmt.Errorf("create session: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Возвращает ID пользователя по UUID
func (sr *SessionsRepo) GetUserIDBySession(uuid string) (int, error) {
	var id int
	err := sr.db.QueryRow(`
		SELECT s.user_id 
		FROM sessions AS s
		INNER JOIN users AS u ON u.id = s.user_id
		WHERE uuid = ? AND expires_at > DATETIME('now')`, uuid).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, errs.ErrSessionNotFound
	} else if err != nil {
		return 0, fmt.Errorf("get user by session: %v", err)
	}
	return id, nil
}

// --------------------------------------------------------------------|

// Удаляет сессию при logout
func (sr *SessionsRepo) DeleteSession(uuid string) error {
	_, err := sr.db.Exec(`DELETE FROM sessions WHERE uuid = ?`, uuid)
	if err != nil {
		return fmt.Errorf("delete session: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Удаляет сессию по userID
func (sr *SessionsRepo) DeleteSessionByID(userID int) error {
	_, err := sr.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	if err != nil {
		return fmt.Errorf("delete session: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Очищает старые сессии
func (sr *SessionsRepo) DeleteExpiredSessions() error {
	_, err := sr.db.Exec(`DELETE FROM sessions WHERE expires_at < DATETIME('now')`)
	if err != nil {
		return fmt.Errorf("delete expired sessions: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Проверяет наличие сессии и срок действия сессии
func (sr *SessionsRepo) IsSessionValid(uuid string) (bool, error) {
	var exists int
	err := sr.db.QueryRow(`
		SELECT EXISTS( 
			SELECT 1
			FROM sessions 
			WHERE uuid = ? AND expires_at > DATETIME('now'))`, uuid).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check session valid: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|
