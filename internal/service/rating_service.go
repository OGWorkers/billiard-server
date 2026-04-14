package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/rating"
	"billiard-server/internal/repository"
)

type PlayerStatsService struct {
	repo *repository.PlayerStatsRepository
}

func NewPlayerStatsService(r *repository.PlayerStatsRepository) *PlayerStatsService {
	return &PlayerStatsService{repo: r}
}

func (s *PlayerStatsService) GetOrCreate(userID, categoryID int64) (*domain.PlayerStats, error) {
	return s.repo.GetOrCreate(userID, categoryID)
}

func (s *PlayerStatsService) GetTop(categoryID int64) ([]rating.RatingTopResponse, error) {
	return s.repo.GetTop(categoryID)
}

func (s *PlayerStatsService) AddPoints(userID, categoryID int64, delta int64) error {
	stats, err := s.repo.GetOrCreate(userID, categoryID)
	if err != nil {
		return err
	}

	stats.Rating += delta

	return s.repo.UpsertRating(stats)
}

func (s *PlayerStatsService) GetUserRating(userID, categoryID int64) (*domain.PlayerStats, error) {
	return s.repo.GetByUserAndCategory(userID, categoryID)
}
