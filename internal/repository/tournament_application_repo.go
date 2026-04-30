package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type TournamentApplicationRepository struct {
	db *gorm.DB
}

func NewTournamentApplicationRepository(db *gorm.DB) *TournamentApplicationRepository {
	return &TournamentApplicationRepository{db: db}
}

func (r *TournamentApplicationRepository) Create(app *domain.TournamentApplication) error {
	return r.db.Create(app).Error
}

func (r *TournamentApplicationRepository) GetByTournamentID(tournamentID int64) ([]domain.TournamentApplication, error) {
	var apps []domain.TournamentApplication
	err := r.db.Where("tournament_id = ?", tournamentID).Order("created_at DESC").Find(&apps).Error
	return apps, err
}

func (r *TournamentApplicationRepository) GetByUserID(userID int64) ([]domain.TournamentApplication, error) {
	var apps []domain.TournamentApplication
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&apps).Error
	return apps, err
}

func (r *TournamentApplicationRepository) GetByID(id int64) (*domain.TournamentApplication, error) {
	var app domain.TournamentApplication
	err := r.db.First(&app, id).Error
	return &app, err
}

func (r *TournamentApplicationRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&domain.TournamentApplication{}).Where("id = ?", id).Update("status", status).Error
}

func (r *TournamentApplicationRepository) CountByTournamentAndUser(tournamentID, userID int64) (int64, error) {
	var count int64
	err := r.db.Model(&domain.TournamentApplication{}).
		Where("tournament_id = ? AND user_id = ?", tournamentID, userID).
		Count(&count).Error
	return count, err
}
