package services

import (
	"database/sql"
	"log"
	"regexp"
	"time"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// --------------------------------------------------------------------|

type AuthService struct {
	ur *repos.UsersRepo
	sr *repos.SessionsRepo
}

// --------------------------------------------------------------------|

// Создает новый Auth Service
func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{
		ur: repos.NewUsersRepo(db),
		sr: repos.NewSessionsRepo(db),
	}
}

// --------------------------------------------------------------------|

// Создаёт нового пользователя
func (auth *AuthService) RegisterUser(u models.User) error {
	ok, err := auth.ur.UserExistsByNickname(u.Nickname)
	if err != nil {
		return err
	}
	if ok {
		return errs.ErrNicknameExists
	}

	ok, err = auth.ur.UserExistsByEmail(u.Email)
	if err != nil {
		return err
	}
	if ok {
		return errs.ErrEmailExists
	}

	u.PasswordHash, err = hashPassword(u.Password)
	if err != nil {
		return err
	}

	err = auth.ur.CreateUser(u)
	if err != nil {
		return err
	}

	log.Println("user registered successfully")

	return nil
}

// --------------------------------------------------------------------|

// Хэширует пароль с использованием bcrypt
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// --------------------------------------------------------------------|

// Авторизует пользователя и создаёт сессию
func (auth *AuthService) LoginUser(loginU models.LoginUser, ttl time.Duration) (*models.AuthorizedUser, error) {
	var user *models.User
	var err error
	if isEmail(loginU.Login) {
		user, err = auth.ur.GetUserByEmail(loginU.Login)
		if err != nil {
			return nil, err
		}
	} else {
		user, err = auth.ur.GetUserByNickname(loginU.Login)
		if err != nil {
			return nil, err
		}
	}

	if !verifyPassword(user.PasswordHash, loginU.Password) {
		return nil, errs.ErrWrongLoginData
	}

	// Удаляем сессию перед входом в форум, если есть другие сессии
	err = auth.sr.DeleteSessionByID(user.ID)
	if err != nil {
		return nil, err
	}

	// Устанавливаем сессию
	token := uuid.NewString()
	expiresAt := time.Now().Add(ttl * time.Hour)

	err = auth.sr.CreateSession(user.ID, token, expiresAt)
	if err != nil {
		return nil, err
	}

	err = auth.ur.SetUserOnline(user.ID, true)
	if err != nil {
		return nil, err
	}

	log.Printf("User %s logged in", user.Nickname)

	return &models.AuthorizedUser{
		UserID:    user.ID,
		UUID:      token,
		ExpiresAt: expiresAt,
		Nickname:  user.Nickname,
	}, nil
}

// --------------------------------------------------------------------|

// Проверяем, что login это email или нет
func isEmail(login string) bool {
	return regexp.MustCompile(`^[a-z0-9._]+@[a-z0-9]+\.[a-z]{2,}$`).MatchString(login)
}

// --------------------------------------------------------------------|

// verifyPassword проверяет, соответствует ли пароль сохраненному паролю
func verifyPassword(hashed, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)) == nil
}

// --------------------------------------------------------------------|

// Удаление сессии и помечаем пользователя оффлайн
func (auth *AuthService) LogoutUser(uuid string) error {
	userID, err := auth.sr.GetUserIDBySession(uuid)
	if err != nil {
		return err
	}

	err = auth.sr.DeleteSession(uuid)
	if err != nil {
		return err
	}

	err = auth.ur.SetUserOnline(userID, false)
	if err != nil {
		return err
	}

	return nil
}

// --------------------------------------------------------------------|

// Проверяем сессию и возвращаем пользователя
func (auth *AuthService) GetUserFromSession(uuid string) (*models.User, error) {
	ok, err := auth.sr.IsSessionValid(uuid)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errs.ErrSessionExpired
	}

	id, err := auth.sr.GetUserIDBySession(uuid)
	if err != nil {
		return nil, err
	}

	user, err := auth.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// --------------------------------------------------------------------|

func (auth *AuthService) GetUserByID(id int) (*models.User, error) {
	return auth.ur.GetUserByID(id)
}

// --------------------------------------------------------------------|
