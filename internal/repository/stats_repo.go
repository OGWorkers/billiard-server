package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *StatsRepository) Upsert(stats *domain.Stats) error {
	return r.db.
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"users", "clubs", "tournaments", "updated_at"}),
		}).
		Create(stats).Error
}
