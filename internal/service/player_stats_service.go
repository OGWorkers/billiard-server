package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/rating"
	"billiard-server/internal/repository"

	"gorm.io/gorm"
)

type PlayerStatsService struct {
	repo *repository.PlayerStatsRepository
}

func NewPlayerStatsService(r *repository.PlayerStatsRepository) *PlayerStatsService {
	return &PlayerStatsService{repo: r}
}

func (s *PlayerStatsService) GetOrCreate(userID, categoryID int64) (*domain.PlayerStats, error) {
	return s.repo.FirstOrCreate(userID, categoryID)
}

func (s *PlayerStatsService) GetTop(categoryID int64, limit, offset int) ([]rating.RatingTopResponse, int64, error) {
	list, total, err := s.repo.GetTop(categoryID, limit, offset)
	if err != nil || len(list) == 0 {
		return list, total, err
	}
	ids := make([]int64, len(list))
	for i := range list {
		ids[i] = list[i].ID
	}
	agg, err := s.repo.GetRecentRatingAggregates(categoryID, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range list {
		a, ok := agg[list[i].ID]
		if !ok {
			continue
		}
		sum := a.SumDelta
		list[i].RecentRatingDelta = &sum
		t := a.LastChangeAt.UTC()
		list[i].LastRatingChangeAt = &t
	}
	return list, total, nil
}

func (s *PlayerStatsService) AddPoints(userID, categoryID int64, delta int64) error {
	return s.repo.AddRatingDelta(userID, categoryID, delta)
}

// ApplyTournamentFinishTx начисляет глобальный рейтинг и статистику матчей по завершённой сетке.
func (s *PlayerStatsService) ApplyTournamentFinishTx(tx *gorm.DB, tour *domain.Tournament, matches []domain.Match) error {
	return applyTournamentRatingTx(tx, s.repo, tour, matches)
}

func (s *PlayerStatsService) GetUserRating(userID, categoryID int64) (*domain.PlayerStats, error) {
	return s.repo.GetByUserAndCategory(userID, categoryID)
}
