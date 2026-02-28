package services

import (
	"database/sql"

	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

type DialogService struct {
	dr *repos.DialogsRepo
}

// --------------------------------------------------------------------|

// Создаёт новый Message Service
func NewDialogService(db *sql.DB) *DialogService {
	return &DialogService{dr: repos.NewDialogsRepo(db)}
}

// --------------------------------------------------------------------|

// Возвращает все диалоги
func (ds *DialogService) GetAllDialogs() ([]models.Dialog, error) {
	dialogs, err := ds.dr.GetAllDialogs()
	if err != nil {
		return nil, err
	}

	for i := range dialogs {
		dialogs[i].LastMessageTimeStr = utils.FormatTime(dialogs[i].LastMessageTime)
	}
	return dialogs, nil
}

// --------------------------------------------------------------------|
