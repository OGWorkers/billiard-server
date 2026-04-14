package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/rating"
	"billiard-server/internal/repository"
)

type RatingService struct {
	repo *repository.RatingRepository
}

func NewRatingService(r *repository.RatingRepository) *RatingService {
	return &RatingService{repo: r}
}

func (s *RatingService) GetOrCreate(userID, categoryID int64) (*domain.Rating, error) {
	return s.repo.GetOrCreate(userID, categoryID)
}

func (s *RatingService) GetTop(categoryID int64) ([]rating.RatingTopResponse, error) {
	return s.repo.GetTop(categoryID)
}

func (s *RatingService) AddPoints(userID, categoryID int64, delta int64) error {
	rating, err := s.repo.GetOrCreate(userID, categoryID)
	if err != nil {
		return err
	}

	rating.Value += delta

	return s.repo.UpsertRating(rating)
}

func (s *RatingService) GetUserRating(userID, categoryID int64) (*domain.Rating, error) {
	return s.repo.GetByUserAndCategory(userID, categoryID)
}
