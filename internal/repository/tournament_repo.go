package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type TournamentRepo struct {
	db *gorm.DB
}

func NewTournamentRepository(db *gorm.DB) domain.TournamentRepository {
	return &TournamentRepo{db: db}
}

func (r *TournamentRepo) Create(t *domain.Tournament) error {
	return r.db.Create(t).Error
}

func (r *TournamentRepo) GetAll() ([]domain.Tournament, error) {
	var tournaments []domain.Tournament
	err := r.db.Preload("Club").Preload("Players").Preload("Matches").Find(&tournaments).Error
	return tournaments, err
}

func (r *TournamentRepo) GetByID(id int64) (*domain.Tournament, error) {
	var t domain.Tournament
	err := r.db.Preload("Club").Preload("Players").Preload("Matches").First(&t, id).Error
	return &t, err
}
