package repos

import (
	"database/sql"
	"fmt"
	"log"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type UsersRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создает новый UsersRepo
func NewUsersRepo(db *sql.DB) *UsersRepo {
	return &UsersRepo{db: db}
}

// --------------------------------------------------------------------|

// Добавление пользователя в БД
func (ur *UsersRepo) CreateUser(user models.User) error {
	_, err := ur.db.Exec(`
			INSERT INTO users (nickname, first_name, last_name, age, gender, email, password_hash, is_online)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, user.Nickname, user.FirstName, user.LastName, user.Age, user.Gender, user.Email, user.PasswordHash, false)
	if err != nil {
		return fmt.Errorf("create user: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Возвращает пользователя по email
func (ur *UsersRepo) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := ur.db.QueryRow(`
		SELECT id, nickname, password_hash 
		FROM users
		WHERE email = ?`, email).Scan(&user.ID, &user.Nickname, &user.PasswordHash)
	if err == sql.ErrNoRows {
		return nil, errs.ErrUserNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get user by email: %v", err)
	}
	return &user, nil
}

// --------------------------------------------------------------------|

// Возвращает пользователя по nickname
func (ur *UsersRepo) GetUserByNickname(nickname string) (*models.User, error) {
	var user models.User
	err := ur.db.QueryRow(`
		SELECT id, nickname, password_hash 
		FROM users
		WHERE nickname = ?`, nickname).Scan(&user.ID, &user.Nickname, &user.PasswordHash)
	if err == sql.ErrNoRows {
		return nil, errs.ErrUserNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get user by nickname: %v", err)
	}
	return &user, nil
}

// --------------------------------------------------------------------|

// Проверяет пользователя по email
func (ur *UsersRepo) UserExistsByEmail(email string) (bool, error) {
	var exists int
	err := ur.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1  
			FROM users
			WHERE email = ?)`, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("user exists by email: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|

// Проверяет пользователя по nickname
func (ur *UsersRepo) UserExistsByNickname(nickname string) (bool, error) {
	var exists int
	err := ur.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 
			FROM users
			WHERE nickname = ?)`, nickname).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("user exists by nickname: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|

// Проверяет пользователя по ID
func (ur *UsersRepo) UserExistsByID(id int) (bool, error) {
	var exists int
	err := ur.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 
			FROM users
			WHERE id = ?)`, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("user exists by id: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|

// Находит пользователя по ID и возвращает данные пользователя
func (ur *UsersRepo) GetUserByID(id int) (*models.User, error) {
	var user models.User
	err := ur.db.QueryRow(`
		SELECT id, nickname, first_name, last_name, age, gender, email, is_online
		FROM users
		WHERE id = ?`, id).Scan(&user.ID, &user.Nickname, &user.FirstName, &user.LastName, &user.Age, &user.Gender, &user.Email, &user.IsOnline)
	if err == sql.ErrNoRows {
		return nil, errs.ErrUserNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get user by id %d: %v", id, err)
	}
	return &user, nil
}

// --------------------------------------------------------------------|

// Обновляет статус is_onlne
func (ur *UsersRepo) SetUserOnline(userID int, online bool) error {
	_, err := ur.db.Exec(`UPDATE users SET is_online = ? WHERE id = ?`, online, userID)
	if err != nil {
		return fmt.Errorf("set user online: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Возвращает всех пользователей
func (ur *UsersRepo) ListAllUsers(userID int) ([]models.User, error) {
	rows, err := ur.db.Query(`
		SELECT id, nickname, is_online 
		FROM users
		WHERE id != ?
		ORDER BY is_online DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list all users: %v", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Nickname, &user.IsOnline)
		if err != nil {
			log.Printf("scan user: %v", err)
			continue
		}
		users = append(users, user)
	}
	return users, nil
}

// --------------------------------------------------------------------|
