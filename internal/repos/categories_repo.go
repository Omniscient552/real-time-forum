package repos

import (
	"database/sql"
	"fmt"
	"log"

	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type CategoriesRepo struct {
	db *sql.DB
}

// --------------------------------------------------------------------|

// Создаёт новый CategoriesRepo
func NewCategoriesRepo(db *sql.DB) *CategoriesRepo {
	return &CategoriesRepo{db: db}
}

// --------------------------------------------------------------------|

// Проверяет существует ли категория с таким ID
func (catr *CategoriesRepo) CategoryExistsByID(id int) (bool, error) {
	var exists int
	err := catr.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM categories
			WHERE id = ?)`, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("category exists by id: %v", err)
	}
	return exists == 1, nil
}

// --------------------------------------------------------------------|

// Возвращает все категории
func (catr *CategoriesRepo) GetAllCategories() ([]models.Category, error) {
	rows, err := catr.db.Query(`
			SELECT id, category_name
			FROM categories`)
	if err != nil {
		return nil, fmt.Errorf("get all categories: %v", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		err = rows.Scan(&c.ID, &c.Name)
		if err != nil {
			log.Printf("scan category: %v", err)
			continue
		}
		categories = append(categories, c)
	}
	return categories, nil
}

// --------------------------------------------------------------------|

// Возвращает все категории одного поста
func (catr *CategoriesRepo) GetCategoriesForPost(postID int) ([]models.Category, error) {
	rows, err := catr.db.Query(`
			SELECT cat.id, cat.category_name
			FROM categories AS cat
			INNER JOIN posts_categories AS pc ON cat.id = pc.category_id
			WHERE pc.post_id = ?`, postID)
	if err != nil {
		return nil, fmt.Errorf("get categories for post: %v", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err = rows.Scan(&category.ID, &category.Name)
		if err != nil {
			log.Printf("scan category: %v", err)
			continue
		}
		categories = append(categories, category)
	}
	return categories, nil
}

// --------------------------------------------------------------------|
