package service

import (
	"errors"
	"url-shortener/internal/models"
	"url-shortener/internal/repository"
	"url-shortener/internal/utils"

	"gorm.io/gorm"
)

var ErrURLNotFound = errors.New("url not found")

type URLService interface {
	ShortenURL(originalURL string) (*models.URL, error)
	GetOriginalURL(code string) (string, error)
}

type urlService struct {
	repo repository.URLRepository
}

func NewURLService(repo repository.URLRepository) URLService {
	return &urlService{repo: repo}
}

func (s *urlService) ShortenURL(originalURL string) (*models.URL, error) {
	// Business Logic: Generate a 6-character code
	shortCode := utils.GenerateSecureShortCode(6)

	urlRecord := &models.URL{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
	}

	if err := s.repo.Create(urlRecord); err != nil {
		return nil, err
	}

	return urlRecord, nil
}

func (s *urlService) GetOriginalURL(code string) (string, error) {
	urlRecord, err := s.repo.GetByShortCode(code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrURLNotFound
		}
		return "", err
	}

	return urlRecord.OriginalURL, nil
}
