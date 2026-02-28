package services

import (
	"database/sql"

	"real-time-forum/internal/models"
	"real-time-forum/internal/repos"
)

// --------------------------------------------------------------------|

type CategoryService struct {
	ctr *repos.CategoriesRepo
}

// --------------------------------------------------------------------|

// Создаёт новый Category Service
func NewCategoryService(db *sql.DB) *CategoryService {
	return &CategoryService{
		ctr: repos.NewCategoriesRepo(db),
	}
}

// --------------------------------------------------------------------|

// Возвращает все категории
func (cts *CategoryService) GetAllCategories() ([]models.Category, error) {
	return cts.ctr.GetAllCategories()
}

// --------------------------------------------------------------------|
