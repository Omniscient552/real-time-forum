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

type PostService struct {
	pr   *repos.PostsRepo
	catr *repos.CategoriesRepo
	lr   *repos.LikesRepo
}

// --------------------------------------------------------------------|

// Создаёт новый Post Service
func NewPostService(db *sql.DB) *PostService {
	return &PostService{
		pr:   repos.NewPostsRepo(db),
		catr: repos.NewCategoriesRepo(db),
		lr:   repos.NewLikesRepo(db),
	}
}

// --------------------------------------------------------------------|

// Создает пост и возвращает его ID
func (ps *PostService) AddPost(p models.Post) (int, error) {
	var catIDs []int
	for _, category := range p.Categories {
		ok, err := ps.catr.CategoryExistsByID(category.ID)
		if err != nil {
			return 0, err
		}
		if !ok {
			return 0, errs.ErrCategoryNotExist
		}
		catIDs = append(catIDs, category.ID)
	}

	postID, err := ps.pr.CreatePost(p, catIDs)
	if err != nil {
		return 0, err
	}

	return postID, nil
}

// --------------------------------------------------------------------|

// Возвращает ленту постов
func (ps *PostService) GetFeed(userID int) ([]models.Post, error) {
	posts, err := ps.pr.GetAllPosts()
	if err != nil {
		return nil, err
	}

	for i := range posts {
		p := &posts[i]
		err = ps.FillPostDetails(p, userID)
		if err != nil {
			return nil, err
		}
	}

	return posts, nil
}

// --------------------------------------------------------------------|

// Возвращает пост по ID с лайками
func (ps *PostService) GetPostDetails(postID, userID int) (*models.Post, error) {
	post, err := ps.pr.GetPostByID(postID)
	if err != nil {
		return nil, err
	}

	err = ps.FillPostDetails(post, userID)
	if err != nil {
		return nil, err
	}

	return post, nil
}

// --------------------------------------------------------------------|

// Возвращает все посты одного пользоваетля с лайками
func (ps *PostService) GetPostsByAuthor(userID int) ([]models.Post, error) {
	posts, err := ps.pr.GetPostsByUser(userID)
	if err != nil {
		return nil, err
	}

	for i := range posts {
		p := &posts[i]
		err = ps.FillPostDetails(p, userID)
		if err != nil {
			return nil, err
		}
	}

	return posts, nil
}

// --------------------------------------------------------------------|

// Возвращает все посты на которые пользоваетль поставил лайк
func (ps *PostService) GetLikedPosts(userID int) ([]models.Post, error) {
	posts, err := ps.pr.GetLikedPostsByUser(userID)
	if err != nil {
		return nil, err
	}

	for i := range posts {
		p := &posts[i]
		err = ps.FillPostDetails(p, userID)
		if err != nil {
			return nil, err
		}
	}

	return posts, nil
}

// --------------------------------------------------------------------|

// Заполняет детали поста
func (ps *PostService) FillPostDetails(p *models.Post, userID int) error {
	var err error
	p.CreatedAtStr = utils.FormatTime(p.CreatedAt)

	p.Categories, err = ps.catr.GetCategoriesForPost(p.ID)
	if err != nil {
		return err
	}

	err = ps.loadCountReactions(p)
	if err != nil {
		return err
	}

	err = ps.loadLikeStatus(p, userID)
	if err != nil {
		return err
	}

	return nil
}

// --------------------------------------------------------------------|

// Возвращает количество лайков и дизлайков
func (ps *PostService) loadCountReactions(p *models.Post) error {
	var err error
	p.LikesCount, err = ps.lr.CountLikes("post", p.ID)
	if err != nil {
		return err
	}

	p.DislikesCount, err = ps.lr.CountDislikes("post", p.ID)
	if err != nil {
		return err
	}
	return nil
}

// --------------------------------------------------------------------|

// Возвращает статус лайка пользователя
func (ps *PostService) loadLikeStatus(p *models.Post, userID int) error {
	ok, err := ps.lr.GetLikeStatus("post", p.ID, userID)
	if errors.Is(err, errs.ErrReactionNotFound) {
		p.LikeStatus = 0
	} else if err != nil {
		return err
	} else if ok {
		p.LikeStatus = 1
	} else {
		p.LikeStatus = -1
	}
	return nil
}

// --------------------------------------------------------------------|
