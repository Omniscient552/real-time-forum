package services

import (
	"database/sql"
	"sort"

	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

type UserService struct {
	ur *repos.UsersRepo
	dr *repos.DialogsRepo
}

// --------------------------------------------------------------------|

// Создает новый User Service
func NewUserService(db *sql.DB) *UserService {
	return &UserService{
		ur: repos.NewUsersRepo(db),
		dr: repos.NewDialogsRepo(db),
	}
}

// --------------------------------------------------------------------|

// Возвращает список всех пользователей (для чата)
func (us *UserService) GetAllUsers(currentUserID int) ([]models.UserWithDialog, error) {
	allUsers, err := us.ur.ListAllUsers(currentUserID)
	if err != nil {
		return nil, err
	}

	dialogs, err := us.dr.GetAllDialogsForUser(currentUserID)
	if err != nil {
		return nil, err
	}

	for i := range dialogs {
		dialogs[i].LastMessageTimeStr = utils.FormatTime(dialogs[i].LastMessageTime)
	}

	dialogMap := make(map[int]models.Dialog)
	for _, d := range dialogs {
		otherID := d.User1
		if otherID == currentUserID {
			otherID = d.User2
		}
		dialogMap[otherID] = d
	}

	result := make([]models.UserWithDialog, 0, len(allUsers))
	for _, u := range allUsers {
		if dialog, exists := dialogMap[u.ID]; exists {
			result = append(result, models.UserWithDialog{
				User:      u,
				HasDialog: true,
				Dialog:    dialog,
			})
		} else {
			result = append(result, models.UserWithDialog{
				User:      u,
				HasDialog: false,
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		a := result[i]
		b := result[j]

		if a.User.IsOnline != b.User.IsOnline {
			return a.User.IsOnline
		}

		hasA := a.HasDialog
		hasB := b.HasDialog

		if hasA != hasB {
			return hasA
		}

		if hasA && hasB {
			return a.Dialog.LastMessageTime.After(b.Dialog.LastMessageTime)
		}

		return a.User.Nickname < b.User.Nickname
	})

	return result, nil
}

// --------------------------------------------------------------------|

// Устанавливает статус пользователя (online/offline)
func (us *UserService) SetUserOnline(userID int, status bool) error {
	return us.ur.SetUserOnline(userID, status)
}

// --------------------------------------------------------------------|
