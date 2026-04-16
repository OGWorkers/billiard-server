package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type StatsRepository struct {
	db *gorm.DB
}

func NewStatsRepository(db *gorm.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) Get() (*domain.Stats, error) {
	var stats domain.Stats

	err := r.db.Where("id = ?", 1).First(&stats).Error

	if err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *StatsRepository) Update(stats *domain.Stats) error {
	return r.db.
		Model(&domain.Stats{}).
		Where("id = ?", 1).
		Updates(map[string]interface{}{
			"users":       stats.Users,
			"clubs":       stats.Clubs,
			"tournaments": stats.Tournaments,
			"updated_at":  gorm.Expr("NOW()"),
		}).Error
}
