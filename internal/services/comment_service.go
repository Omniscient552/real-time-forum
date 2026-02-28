package services

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

type CommentService struct {
	cr *repos.CommentsRepo
	pr *repos.PostsRepo
	lr *repos.LikesRepo
}

// --------------------------------------------------------------------|

// Создаёт новый Comment Service
func NewCommentService(db *sql.DB) *CommentService {
	return &CommentService{
		cr: repos.NewCommentsRepo(db),
		pr: repos.NewPostsRepo(db),
		lr: repos.NewLikesRepo(db),
	}
}

// --------------------------------------------------------------------|

// Создаёт новый комментарий
func (cs *CommentService) AddComment(c models.Comment) error {
	ok, err := cs.pr.PostExistsByID(c.PostID)
	if err != nil {
		return err
	}
	if !ok {
		return errs.ErrPostNotFound
	}

	err = cs.cr.CreateComment(c)
	if err != nil {
		return err
	}

	return nil
}

// --------------------------------------------------------------------|

// Заполняет детали комментарий
func (cs *CommentService) FillCommentDetails(post *models.Post, userID int) error {
	var err error
	post.Comments, err = cs.cr.GetCommentsByPost(post.ID)
	if err != nil {
		return err
	}

	for i := range post.Comments {
		c := &post.Comments[i]

		c.CreatedAtStr = utils.FormatTime(c.CreatedAt)

		err = cs.loadCountReactions(c)
		if err != nil {
			return err
		}

		err = cs.loadLikeStatus(c, userID)
		if err != nil {
			return err
		}
	}
	return nil
}

// --------------------------------------------------------------------|

// Возвращает количество лайков и дизлайков
func (cs *CommentService) loadCountReactions(c *models.Comment) error {
	var err error
	c.CountReactions.LikesCount, err = cs.lr.CountLikes("comment", c.ID)
	if err != nil {
		return err
	}

	c.CountReactions.DislikesCount, err = cs.lr.CountDislikes("comment", c.ID)
	if err != nil {
		return err
	}
	return nil
}

// --------------------------------------------------------------------|

// Возвращает статус лайка пользователя
func (cs *CommentService) loadLikeStatus(c *models.Comment, userID int) error {
	ok, err := cs.lr.GetLikeStatus("comment", c.ID, userID)
	if errors.Is(err, errs.ErrReactionNotFound) {
		c.LikeStatus = 0
	} else if err != nil {
		return err
	} else if ok {
		c.LikeStatus = 1
	} else {
		c.LikeStatus = -1
	}
	return nil
}

// --------------------------------------------------------------------|
