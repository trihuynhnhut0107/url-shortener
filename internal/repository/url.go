package repository

import (
	"url-shortener/internal/models"

	"gorm.io/gorm"
)

type URLRepository interface {
	Create(url *models.URL) error
	GetByShortCode(code string) (*models.URL, error)
}

type gormURLRepository struct {
	db *gorm.DB
}

func NewGORMURLRepository(db *gorm.DB) URLRepository {
	return &gormURLRepository{db: db}
}

func (r *gormURLRepository) Create(url *models.URL) error {
	return r.db.Create(url).Error
}

func (r *gormURLRepository) GetByShortCode(code string) (*models.URL, error) {
	var url models.URL
	err := r.db.Where("short_code = ?", code).First(&url).Error
	if err != nil {
		return nil, err
	}
	return &url, nil
}
