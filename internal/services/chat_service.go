package services

import (
	"database/sql"
	"time"

	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type ChatService struct {
	ms *MessageService
	ds *DialogService
}

// --------------------------------------------------------------------|

// Создаёт новый Chat Service
func NewChatService(db *sql.DB) *ChatService {
	return &ChatService{
		ms: NewMessageService(db),
		ds: NewDialogService(db),
	}
}

// --------------------------------------------------------------------|

// Создаёт запись в БД и возвращает сообщение
func (chat *ChatService) AddMessage(message models.Message) (*models.Message, error) {
	message.CreatedAt = time.Now()
	id, err := chat.ms.AddMessage(message)
	if err != nil {
		return nil, err
	}

	fullMsg, err := chat.ms.GetMessage(id)
	if err != nil {
		return nil, err
	}

	dialog := models.Dialog{
		LastMessage:     message.Content,
		LastMessageTime: message.CreatedAt,
	}

	if message.SenderID < message.RecipientID {
		dialog.User1 = message.SenderID
		dialog.User2 = message.RecipientID
	} else {
		dialog.User1 = message.RecipientID
		dialog.User2 = message.SenderID
	}

	exists, err := chat.ds.dr.DialogExists(dialog.User1, dialog.User2)
	if err != nil {
		return nil, err
	}

	if !exists {
		err = chat.ds.dr.CreateDialog(dialog)
	} else {
		err = chat.ds.dr.UpdateDialog(dialog)
	}

	if err != nil {
		return nil, err
	}

	return fullMsg, nil
}

// --------------------------------------------------------------------|

// Возвращает по 10 сообщении
func (chat *ChatService) GetMessages(currentUserID, otherUserID, offset int) ([]models.Message, error) {
	return chat.ms.GetMessages(currentUserID, otherUserID, offset)
}

// --------------------------------------------------------------------|
