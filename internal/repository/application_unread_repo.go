package repository

import (
	"errors"
	"time"

	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type ApplicationUnreadRepository struct {
	db *gorm.DB
}

func NewApplicationUnreadRepository(db *gorm.DB) *ApplicationUnreadRepository {
	return &ApplicationUnreadRepository{db: db}
}

func (r *ApplicationUnreadRepository) GetMyApplicationsSeenAt(userID int64) (*time.Time, error) {
	var row domain.UserApplicationUnreadState
	err := r.db.Where("user_id = ?", userID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row.MyApplicationsSeenAt, nil
}

func (r *ApplicationUnreadRepository) UpsertMyApplicationsSeen(userID int64, at time.Time) error {
	var existing domain.UserApplicationUnreadState
	err := r.db.Where("user_id = ?", userID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row := domain.UserApplicationUnreadState{
			UserID:               userID,
			MyApplicationsSeenAt: &at,
		}
		return r.db.Create(&row).Error
	}
	if err != nil {
		return err
	}
	return r.db.Model(&existing).Updates(map[string]any{
		"my_applications_seen_at": at,
		"updated_at":              at,
	}).Error
}

func (r *ApplicationUnreadRepository) GetManagerInvitationsSeenAt(userID int64) (*time.Time, error) {
	var row domain.UserApplicationUnreadState
	err := r.db.Where("user_id = ?", userID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row.ManagerInvitationsSeenAt, nil
}

func (r *ApplicationUnreadRepository) UpsertManagerInvitationsSeen(userID int64, at time.Time) error {
	var existing domain.UserApplicationUnreadState
	err := r.db.Where("user_id = ?", userID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row := domain.UserApplicationUnreadState{
			UserID:                   userID,
			ManagerInvitationsSeenAt: &at,
		}
		return r.db.Create(&row).Error
	}
	if err != nil {
		return err
	}
	return r.db.Model(&existing).Updates(map[string]any{
		"manager_invitations_seen_at": at,
		"updated_at":                  at,
	}).Error
}

func (r *ApplicationUnreadRepository) GetOrganizerSeenAt(userID, tournamentID int64) (*time.Time, error) {
	var row domain.OrganizerTournamentApplicationSeen
	err := r.db.Where("user_id = ? AND tournament_id = ?", userID, tournamentID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row.SeenAt, nil
}

func (r *ApplicationUnreadRepository) UpsertOrganizerSeen(userID, tournamentID int64, at time.Time) error {
	var existing domain.OrganizerTournamentApplicationSeen
	err := r.db.Where("user_id = ? AND tournament_id = ?", userID, tournamentID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row := domain.OrganizerTournamentApplicationSeen{
			UserID:       userID,
			TournamentID: tournamentID,
			SeenAt:       at,
		}
		return r.db.Create(&row).Error
	}
	if err != nil {
		return err
	}
	return r.db.Model(&existing).Updates(map[string]any{
		"seen_at":    at,
		"updated_at": at,
	}).Error
}
