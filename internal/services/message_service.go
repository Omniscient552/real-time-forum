package services

import (
	"database/sql"
	"fmt"
	"time"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

type MessageService struct {
	mr *repos.MessagesRepo
	ur *repos.UsersRepo
}

// --------------------------------------------------------------------|

// Создает новый Message Service
func NewMessageService(db *sql.DB) *MessageService {
	return &MessageService{
		mr: repos.NewMessagesRepo(db),
		ur: repos.NewUsersRepo(db),
	}
}

// --------------------------------------------------------------------|

// Создаёт новое сообщение
func (ms *MessageService) AddMessage(m models.Message) (int, error) {
	if err := utils.ValidateMessage(m.Content); err != nil {
		return 0, err
	}

	if m.SenderID == m.RecipientID {
		return 0, fmt.Errorf("the user cannot send a message to himself")
	}

	ok, err := ms.ur.UserExistsByID(m.RecipientID)
	if err != nil {
		return 0, err
	} else if !ok {
		return 0, errs.ErrUserNotFound
	}

	id, err := ms.mr.CreateMessage(m)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// --------------------------------------------------------------------|

// Возвращает одно сообщение
func (ms *MessageService) GetMessage(id int) (*models.Message, error) {
	message, err := ms.mr.GetMessageByID(id)
	if err != nil {
		return nil, err
	}
	message.CreatedAtStr = message.CreatedAt.Format(time.TimeOnly)
	return message, nil
}

// --------------------------------------------------------------------|

// Возвращает по 10 сообщении между пользователями
func (ms *MessageService) GetMessages(currentUser, otherUser, offset int) ([]models.Message, error) {
	if currentUser == otherUser {
		return nil, fmt.Errorf("the user cannot send a message to himself")
	}

	var id int
	var err error
	if offset == 0 {
		id, err = ms.mr.GetLastMessageID()
		if err != nil {
			return nil, err
		}
	} else if offset == 1 {
		return nil, nil
	} else {
		id = offset
	}

	messages, err := ms.mr.GetMessagesBetweenUsers(currentUser, otherUser, id)
	if err != nil {
		return nil, err
	}

	for i := range messages {
		m := &messages[i]
		m.CreatedAtStr = m.CreatedAt.Format(time.TimeOnly)
	}
	return messages, nil
}

// --------------------------------------------------------------------|
