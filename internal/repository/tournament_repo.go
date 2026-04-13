package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/repository/scopes"

	"gorm.io/gorm"
)

type TournamentRepository struct {
	db *gorm.DB
}

func NewTournamentRepository(db *gorm.DB) *TournamentRepository {
	return &TournamentRepository{db: db}
}

func (r *TournamentRepository) Create(t *domain.Tournament) (*domain.Tournament, error) {
	if err := r.db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TournamentRepository) GetAll(clubID, participantID *int64) ([]domain.Tournament, error) {
	var tournaments []domain.Tournament

	query := r.db.Preload("Club").Preload("Players").Preload("Matches").Order("created_at DESC")

	if clubID != nil {
		query = query.Where("club_id = ?", *clubID)
	}

	if participantID != nil {
		query = query.Scopes(scopes.ByParticipant(*participantID))
	}

	err := query.Find(&tournaments).Error
	return tournaments, err
}

func (r *TournamentRepository) GetByID(id int64) (*domain.Tournament, error) {
	var t domain.Tournament
	err := r.db.Preload("Club").Preload("Club.Managers").Preload("Players").Preload("Matches").First(&t, id).Error
	return &t, err
}

func (r *TournamentRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Tournament{}).Where("id = ?", id).Updates(updates).Error
}

func (r *TournamentRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.Tournament{}).Error
}

func (r *TournamentRepository) AddPlayer(tournamentID, userID int64) error {
	var tour domain.Tournament

	if err := r.db.First(&tour, tournamentID).Error; err != nil {
		return err
	}

	var user domain.User
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}

	return r.db.Model(&tour).Association("Players").Append(&user)
}

func (r *TournamentRepository) RemovePlayer(tournamentID, userID int64) error {
	var tour domain.Tournament

	if err := r.db.First(&tour, tournamentID).Error; err != nil {
		return err
	}

	var user domain.User
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}

	return r.db.Model(&tour).Association("Players").Delete(&user)
}

func (r *TournamentRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&domain.Tournament{}).Where("id = ?", id).Update("status", status).Error
}
