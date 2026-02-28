package repos

import (
	"database/sql"
	"fmt"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type LikesRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создаёт новый LikesRepo
func NewLikesRepo(db *sql.DB) *LikesRepo {
	return &LikesRepo{db: db}
}

// --------------------------------------------------------------------|

// Добавление реакцию
func (lr *LikesRepo) AddLike(like models.Like) error {
	_, err := lr.db.Exec(`
			INSERT INTO likes (user_id, target_type, target_id, is_like)
			VALUES (?, ?, ?, ?)`, like.UserID, like.TargetType, like.TargetID, like.IsLike)
	if err != nil {
		return fmt.Errorf("add like: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Обновление реакцию
func (lr *LikesRepo) UpdateLike(like models.Like, newLike bool) error {
	_, err := lr.db.Exec(`
			UPDATE likes
			SET is_like = ?
			WHERE user_id = ? AND target_type = ? AND target_id = ?`, newLike, like.UserID, like.TargetType, like.TargetID)
	if err != nil {
		return fmt.Errorf("update like: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Удаляет реакцию
func (lr *LikesRepo) DeleteLike(like models.Like) error {
	_, err := lr.db.Exec(`
			DELETE FROM likes
			WHERE user_id = ? AND target_type = ? AND target_id = ?`, like.UserID, like.TargetType, like.TargetID)
	if err != nil {
		return fmt.Errorf("delete like: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// true, nil == like
// false, nil == dislike
// false, error == error and IF error == reaction not found => like don't exist ELSE error == error
// ----
// Проверяет поставил ли пользователь лайк на этот объект
func (lr *LikesRepo) GetLikeStatus(targetType string, targetID, userID int) (bool, error) {
	var isLike bool
	err := lr.db.QueryRow(`
			SELECT is_like
			FROM likes
			WHERE target_type = ? AND target_id = ? AND user_id = ?`, targetType, targetID, userID).Scan(&isLike)
	if err == sql.ErrNoRows {
		return false, errs.ErrReactionNotFound
	} else if err != nil {
		return false, fmt.Errorf("get like status: %v", err)
	}
	return isLike, nil
}

// --------------------------------------------------------------------|

// Возвращает количество лайков для одного объекта
func (lr *LikesRepo) CountLikes(targetType string, targetID int) (int, error) {
	var count int
	err := lr.db.QueryRow(`
		SELECT COUNT(*) 
		FROM likes
		WHERE target_type = ? AND target_id = ? AND is_like = true`, targetType, targetID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count likes: %v", err)
	}
	return count, nil
}

// --------------------------------------------------------------------|

// Возвращает количество дизлайков для одного объекта
func (lr *LikesRepo) CountDislikes(targetType string, targetID int) (int, error) {
	var count int
	err := lr.db.QueryRow(`
		SELECT COUNT(*) 
		FROM likes
		WHERE target_type = ? AND target_id = ? AND is_like = false`, targetType, targetID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count likes: %v", err)
	}
	return count, nil
}

// --------------------------------------------------------------------|
