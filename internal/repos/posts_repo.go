package repos

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"real-time-forum/internal/errs"
	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type PostsRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создаёт новый PostsRepo
func NewPostsRepo(db *sql.DB) *PostsRepo {
	return &PostsRepo{db: db}
}

// --------------------------------------------------------------------|

// Добавление поста в БД и возвращает ID созданного поста
func (pr *PostsRepo) CreatePost(post models.Post, catIDs []int) (id int, err error) {
	tx, err := pr.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("create post: %v", err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	res, err := tx.Exec(`
			INSERT INTO posts(title, content, user_id, created_at)
			VALUES (?, ?, ?, ?)`, post.Title, post.Content, post.User.ID, time.Now())
	if err != nil {
		return 0, fmt.Errorf("create post: %v", err)
	}

	id64, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create post: %v", err)
	}

	id = int(id64)

	for _, cID := range catIDs {
		_, err = tx.Exec(`
				INSERT INTO posts_categories(post_id, category_id)
				VALUES (?, ?)`, id, cID)
		if err != nil {
			return 0, fmt.Errorf("create post: %v", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("create post: %v", err)
	}

	return
}

// --------------------------------------------------------------------|

// Проверяет существует ли пост с таким ID
func (pr *PostsRepo) PostExistsByID(id int) (bool, error) {
	var exists int
	err := pr.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 
			FROM posts
			WHERE id = ?)`, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("post exists by id: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|

// Возвращает данные всех постов
func (pr *PostsRepo) GetAllPosts() ([]models.Post, error) {
	rows, err := pr.db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.nickname
			FROM posts AS p
			LEFT JOIN users AS u ON p.user_id = u.id
			ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("get all posts: %v", err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err = rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.User.Nickname)
		if err != nil {
			log.Printf("scan post: %v", err)
			continue
		}
		posts = append(posts, p)
	}
	return posts, nil
}

// --------------------------------------------------------------------|

// Находит пост по ID и возвращает данные поста
func (pr *PostsRepo) GetPostByID(id int) (*models.Post, error) {
	var post models.Post
	err := pr.db.QueryRow(`
		SELECT p.id, p.title, p.content, p.created_at, u.nickname
		FROM posts AS p
		LEFT JOIN users AS u ON p.user_id = u.id
		WHERE p.id = ?`, id).Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.User.Nickname)
	if err == sql.ErrNoRows {
		return nil, errs.ErrPostNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get post by id %d: %v", id, err)
	}

	return &post, nil
}

// --------------------------------------------------------------------|

// Возвращает все посты одного пользователя
func (pr *PostsRepo) GetPostsByUser(userID int) ([]models.Post, error) {
	rows, err := pr.db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.nickname
			FROM posts AS p
			LEFT JOIN users AS u ON p.user_id = u.id
			WHERE p.user_id = ?
			ORDER BY p.created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("get post by user: %v", err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err = rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.User.Nickname)
		if err != nil {
			log.Printf("scan post: %v", err)
			continue
		}
		posts = append(posts, p)
	}
	return posts, nil
}

// --------------------------------------------------------------------|

// Возвращает все посты одной категорий
func (pr *PostsRepo) GetPostsByCategory(catID int) ([]models.Post, error) {
	rows, err := pr.db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.nickname
			FROM posts AS p
			LEFT JOIN users AS u ON p.user_id = u.id
			LEFT JOIN posts_categories AS pc ON p.id = pc.post_id
			LEFT JOIN categories AS cat ON cat.id = pc.category_id
			WHERE cat.id = ?
			GROUP BY p.id
			ORDER BY p.created_at DESC`, catID)
	if err != nil {
		return nil, fmt.Errorf("get posts by category: %v", err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err = rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.User.Nickname)
		if err != nil {
			log.Printf("scan post: %v", err)
			continue
		}
		posts = append(posts, p)
	}
	return posts, nil
}

// --------------------------------------------------------------------|

// Возвращает все посты на которые пользователь поставил лайк
func (pr *PostsRepo) GetLikedPostsByUser(userID int) ([]models.Post, error) {
	rows, err := pr.db.Query(`
			SELECT p.id, p.title, p.content, p.created_at, u.nickname
			FROM posts AS p
			LEFT JOIN users AS u ON p.user_id = u.id
			LEFT JOIN likes AS l ON p.id = l.target_id
			WHERE l.target_type = 'post' AND l.is_like = 1 AND l.user_id = ?
			ORDER BY p.created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("get posts by user like: %v", err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err = rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.User.Nickname)
		if err != nil {
			log.Printf("scan posts: %v", err)
			continue
		}
		posts = append(posts, p)
	}

	return posts, nil
}

// --------------------------------------------------------------------|
