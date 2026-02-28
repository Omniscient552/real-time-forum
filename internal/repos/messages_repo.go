package repos

import (
	"database/sql"
	"fmt"
	"log"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type MessagesRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создаёт новый MessagesRepo
func NewMessagesRepo(db *sql.DB) *MessagesRepo {
	return &MessagesRepo{db: db}
}

// --------------------------------------------------------------------|

// Создаёт новую запись в базе данных
func (mr *MessagesRepo) CreateMessage(message models.Message) (int, error) {
	res, err := mr.db.Exec(`
			INSERT INTO private_chat (sender_id, recipient_id, content, created_at)
			VALUES (?, ?, ?, ?)`, message.SenderID, message.RecipientID, message.Content, message.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("create message: %v", err)
	}

	id64, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id64), nil
}

// --------------------------------------------------------------------|

// Возвращает одно сообщение
func (mr *MessagesRepo) GetMessageByID(id int) (*models.Message, error) {
	var m models.Message
	err := mr.db.QueryRow(`
		SELECT pc.id, pc.content, pc.created_at, pc.sender_id, pc.recipient_id, s.nickname, r.nickname
		FROM private_chat AS pc
		INNER JOIN users AS s ON s.id = pc.sender_id 
		INNER JOIN users AS r ON r.id = pc.recipient_id 
		WHERE pc.id = ?`, id).Scan(&m.ID, &m.Content, &m.CreatedAt, &m.SenderID, &m.RecipientID, &m.SenderName, &m.RecipientName)
	if err == sql.ErrNoRows {
		return nil, errs.ErrMessageNotFound
	} else if err != nil {
		return nil, err
	}
	return &m, nil
}

// --------------------------------------------------------------------|

// Возвращает сообщение между пользователями по 10
func (mr *MessagesRepo) GetMessagesBetweenUsers(currentUser, otherUser, offset int) ([]models.Message, error) {
	rows, err := mr.db.Query(`
				SELECT pc.id, pc.content, pc.created_at, pc.sender_id, pc.recipient_id, s.nickname, r.nickname
				FROM private_chat AS pc
				INNER JOIN users AS s ON s.id = pc.sender_id 
				INNER JOIN users AS r ON r.id = pc.recipient_id 
				WHERE pc.id < ? AND ((pc.sender_id = ? AND pc.recipient_id = ?) OR (pc.recipient_id = ? AND pc.sender_id = ?))
				ORDER BY pc.id DESC
				LIMIT 10`, offset, currentUser, otherUser, currentUser, otherUser)
	if err != nil {
		return nil, fmt.Errorf("get messages between users: %v", err)
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var m models.Message
		err = rows.Scan(&m.ID, &m.Content, &m.CreatedAt, &m.SenderID, &m.RecipientID, &m.SenderName, &m.RecipientName)
		if err != nil {
			log.Printf("scan message: %v", err)
			continue
		}
		messages = append(messages, m)
	}
	return messages, nil
}

// --------------------------------------------------------------------|

// Возвращает последний id для сообщении
func (mr *MessagesRepo) GetLastMessageID() (int, error) {
	var id int
	err := mr.db.QueryRow(`
			SELECT seq
			FROM sqlite_sequence
			WHERE name = 'private_chat'`).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("there is no message")
	}
	if err != nil {
		return 0, err
	}
	return id + 1, nil
}

// --------------------------------------------------------------------|
