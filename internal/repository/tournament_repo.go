package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/repository/scopes"
	"time"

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

	query := r.db.Preload("Club").Preload("Participants").Order("created_at DESC")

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
	err := r.db.Preload("Club").Preload("Club.Managers").Preload("Participants").Preload("Participants.User").First(&t, id).Error
	return &t, err
}

func (r *TournamentRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Tournament{}).Where("id = ?", id).Updates(updates).Error
}

func (r *TournamentRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.Tournament{}).Error
}

func (r *TournamentRepository) AddPlayer(tournamentID, userID int64) error {
	participant := domain.TournamentParticipant{
		TournamentID: tournamentID,
		UserID:       userID,
		Status:       domain.PlayerRegistered,
		RegisteredAt: time.Now(),
	}

	return r.db.Create(&participant).Error
}

func (r *TournamentRepository) RemovePlayer(tournamentID, userID int64) error {
	return r.db.Where("tournament_id = ? AND user_id = ?", tournamentID, userID).Delete(&domain.TournamentParticipant{}).Error
}

func (r *TournamentRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&domain.Tournament{}).Where("id = ?", id).Update("status", status).Error
}

func (r *TournamentRepository) CountParticipant(tournamentID, userID int64, count *int64) error {
	return r.db.Model(&domain.TournamentParticipant{}).
		Where("tournament_id = ? AND user_id = ?", tournamentID, userID).
		Count(count).Error
}

func (r *TournamentRepository) CreateBracket(b *domain.Bracket) (int64, error) {
	if err := r.db.Create(b).Error; err != nil {
		return 0, err
	}
	return b.ID, nil
}

func (r *TournamentRepository) GetBracketById(id int64) (*domain.Bracket, error) {
	var bracket domain.Bracket

	err := r.db.Where("id = ?", id).First(&bracket).Error

	if err != nil {
		return nil, err
	}

	return &bracket, nil
}

func (r *TournamentRepository) GetMatchesByBracketId(bracketID int64) ([]domain.Match, error) {
	var matches []domain.Match

	err := r.db.Where("bracket_id = ?", bracketID).Order("round ASC, match_order ASC").Find(&matches).Error

	if err != nil {
		return nil, err
	}

	return matches, nil
}

func (r *TournamentRepository) GetParticipants(tournamentID int64) ([]domain.TournamentParticipant, error) {
	var participants []domain.TournamentParticipant

	err := r.db.
		Where("tournament_id = ?", tournamentID).
		Preload("User").
		Order("seed ASC").
		Find(&participants).Error

	if err != nil {
		return nil, err
	}

	return participants, nil
}

func (r *TournamentRepository) GetBracketByTournamentID(tournamentID int64) (*domain.Bracket, error) {
	var tournament domain.Tournament

	err := r.db.Select("id, bracket_id").First(&tournament, tournamentID).Error

	if err != nil {
		return nil, err
	}

	var bracket domain.Bracket

	err = r.db.Where("id = ?", tournament.BracketID).First(&bracket).Error

	if err != nil {
		return nil, err
	}

	return &bracket, nil
}

func (r *TournamentRepository) LockBracket(bracketID int64) error {
	return r.db.Model(&domain.Bracket{}).Where("id = ?", bracketID).Update("is_locked", true).Error
}

func (r *TournamentRepository) Count() (int64, error) {
	var count int64

	err := r.db.Model(&domain.Tournament{}).Count(&count).Error

	return count, err
}
