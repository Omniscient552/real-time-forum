package repos

import (
	"database/sql"
	"fmt"
	"log"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type DialogsRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создаёт новый DialogsRepo
func NewDialogsRepo(db *sql.DB) *DialogsRepo {
	return &DialogsRepo{db: db}
}

// --------------------------------------------------------------------|

// user1 < user2 | 1 < 2
// Создаёт новую запись в базе данных
func (dr *DialogsRepo) CreateDialog(dialog models.Dialog) error {
	_, err := dr.db.Exec(`
			INSERT INTO dialogs (user1, user2, last_message, last_message_time)
			VALUES (?, ?, ?, ?)`, dialog.User1, dialog.User2, dialog.LastMessage, dialog.LastMessageTime)
	if err != nil {
		return fmt.Errorf("create dialog: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Обновляем последную запись
func (dr *DialogsRepo) UpdateDialog(dialog models.Dialog) error {
	_, err := dr.db.Exec(`
			UPDATE dialogs
			SET last_message = ?, last_message_time = ?
			WHERE user1 = ? AND user2 = ?`,
		dialog.LastMessage, dialog.LastMessageTime, dialog.User1, dialog.User2)
	if err != nil {
		return fmt.Errorf("update dialog: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Проверяет существует ли сообщение между пользователями
// true, nil = существует
// false, nil = не существует
// false, error = ошибка
func (dr *DialogsRepo) DialogExists(u1, u2 int) (bool, error) {
	var exists int
	err := dr.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM dialogs
			WHERE user1 = ? AND user2 = ?)`, u1, u2).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("dialog exists: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|

// Возвращает все диалоги
func (dr *DialogsRepo) GetAllDialogs() ([]models.Dialog, error) {
	rows, err := dr.db.Query(`
				SELECT user1, user2, last_message, last_message_time
				FROM dialogs
				ORDER BY last_message_time DESC`)
	if err != nil {
		return nil, fmt.Errorf("get all dialogs: %v", err)
	}
	defer rows.Close()

	var dialogs []models.Dialog
	for rows.Next() {
		var dialog models.Dialog
		err = rows.Scan(&dialog.User1, &dialog.User2, &dialog.LastMessage, &dialog.LastMessageTime)
		if err != nil {
			log.Printf("scan dialog: %v", err)
			continue
		}
		dialogs = append(dialogs, dialog)
	}
	return dialogs, nil
}

// --------------------------------------------------------------------|

// Возвращает диалог по ID
func (dr *DialogsRepo) GetDialogByID(id int) (*models.Dialog, error) {
	var dialog models.Dialog
	err := dr.db.QueryRow(`
		SELECT user1, user2, last_message, last_message_time
		FROM dialogs
		WHERE id = ?`, id).Scan(&dialog.User1, &dialog.User2, &dialog.LastMessage, &dialog.LastMessageTime)
	if err == sql.ErrNoRows {
		return nil, errs.ErrDialogNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get dialog by id: %v", err)
	}
	return &dialog, nil
}

// --------------------------------------------------------------------|

// Возвращает все диалоги для одного пользователя
func (dr *DialogsRepo) GetAllDialogsForUser(currentUser int) ([]models.Dialog, error) {
	rows, err := dr.db.Query(`
				SELECT user1, user2, last_message, last_message_time
				FROM dialogs
				WHERE user1 = ? OR user2 = ?
				ORDER BY last_message_time DESC`, currentUser, currentUser)
	if err != nil {
		return nil, fmt.Errorf("get all dialogs for user: %v", err)
	}
	defer rows.Close()

	var dialogs []models.Dialog
	for rows.Next() {
		var dialog models.Dialog
		err = rows.Scan(&dialog.User1, &dialog.User2, &dialog.LastMessage, &dialog.LastMessageTime)
		if err != nil {
			log.Printf("scan dialog: %v", err)
			continue
		}
		dialogs = append(dialogs, dialog)
	}
	return dialogs, nil
}

// --------------------------------------------------------------------|
