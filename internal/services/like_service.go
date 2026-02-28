package services

import (
	"database/sql"
	"errors"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"
)

// --------------------------------------------------------------------|

type LikeService struct {
	pr *repos.PostsRepo
	cr *repos.CommentsRepo
	lr *repos.LikesRepo
}

// --------------------------------------------------------------------|

// Создаёт новый Like Service
func NewLikeService(db *sql.DB) *LikeService {
	return &LikeService{
		pr: repos.NewPostsRepo(db),
		cr: repos.NewCommentsRepo(db),
		lr: repos.NewLikesRepo(db),
	}
}

// --------------------------------------------------------------------|

// Проверяет существует ли такой пост или комментарий
func (ls *LikeService) checkTarget(targetID int, targetType string) error {
	if targetType == "post" {
		ok, err := ls.pr.PostExistsByID(targetID)
		if err != nil {
			return err
		}
		if !ok {
			return errs.ErrPostNotFound
		}
	} else {
		ok, err := ls.cr.CommentExistsByID(targetID)
		if err != nil {
			return err
		} else if !ok {
			return errs.ErrCommentNotExist
		}
	}
	return nil
}

// --------------------------------------------------------------------|

// Устанавливает лайк для поста
func (ls *LikeService) SetReaction(like models.Like) error {

	err := ls.checkTarget(like.TargetID, like.TargetType)
	if err != nil {
		return err
	}

	currentIsLike, err := ls.lr.GetLikeStatus(like.TargetType, like.TargetID, like.UserID)

	// Если нет лайка
	if errors.Is(err, errs.ErrReactionNotFound) {
		if like.IsLike {
			// создать like
			return ls.lr.AddLike(like)
		}
		// создать dislike (is_like = false)
		return ls.lr.AddLike(like)
	}

	// Если другая ошибка
	if err != nil {
		return err
	}

	// currentIsLike = true => like
	// currentIsLike = false => dislike

	// Если существует лайк
	if currentIsLike {
		if like.IsLike {
			return ls.lr.DeleteLike(like)
		}
		// like => dislike
		return ls.lr.UpdateLike(like, false)
	}

	// Если существует дизлайк
	if !currentIsLike {
		if !like.IsLike {
			return ls.lr.DeleteLike(like)
		}
		// dislike => like
		return ls.lr.UpdateLike(like, true)
	}

	return nil
}

// --------------------------------------------------------------------|
