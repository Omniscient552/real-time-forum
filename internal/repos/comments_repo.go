package repos

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type CommentsRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создаёт новый CommentsRepo
func NewCommentsRepo(db *sql.DB) *CommentsRepo {
	return &CommentsRepo{db: db}
}

// --------------------------------------------------------------------|

// Добавляет комментарий в БД
func (cr *CommentsRepo) CreateComment(comment models.Comment) error {
	_, err := cr.db.Exec(`
			INSERT INTO comments (content, user_id, post_id, created_at)
			VALUES (?, ?, ?, ?)`, comment.Content, comment.User.ID, comment.PostID, time.Now())
	if err != nil {
		return fmt.Errorf("create comment: %v", err)
	}
	return nil
}

// --------------------------------------------------------------------|

// Проверяет существует ли комментарии с таким ID
func (cr *CommentsRepo) CommentExistsByID(id int) (bool, error) {
	var exists int
	err := cr.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 
			FROM comments
			WHERE id = ?)`, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("comment exists by id: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|

// Возвращает все комментарии определенного поста
func (cr *CommentsRepo) GetCommentsByPost(id int) ([]models.Comment, error) {
	rows, err := cr.db.Query(`
			SELECT c.id, c.content, c.created_at, u.nickname
			FROM comments AS c
			INNER JOIN users AS u ON c.user_id = u.id
			WHERE c.post_id = ?
			ORDER BY c.created_at DESC`, id)
	if err != nil {
		return nil, fmt.Errorf("get comments by postID: %v", err)
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		err = rows.Scan(&c.ID, &c.Content, &c.CreatedAt, &c.User.Nickname)
		if err != nil {
			log.Printf("scan comment: %v", err)
			continue
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// --------------------------------------------------------------------|
