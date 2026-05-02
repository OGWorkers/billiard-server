package repository

import (
	"billiard-server/internal/domain"
	"time"

	"gorm.io/gorm"
)

type ClubManagerInvitationRepository struct {
	db *gorm.DB
}

func NewClubManagerInvitationRepository(db *gorm.DB) *ClubManagerInvitationRepository {
	return &ClubManagerInvitationRepository{db: db}
}

func (r *ClubManagerInvitationRepository) Create(inv *domain.ClubManagerInvitation) error {
	return r.db.Create(inv).Error
}

func (r *ClubManagerInvitationRepository) GetByID(id int64) (*domain.ClubManagerInvitation, error) {
	var inv domain.ClubManagerInvitation
	err := r.db.Preload("Club").Preload("Sender").Preload("Recipient").First(&inv, id).Error
	return &inv, err
}

func (r *ClubManagerInvitationRepository) HasActivePending(clubID, recipientID int64, now time.Time) (bool, error) {
	var n int64
	err := r.db.Model(&domain.ClubManagerInvitation{}).
		Where("club_id = ? AND recipient_id = ?", clubID, recipientID).
		Where("status = ?", domain.ClubManagerInvitationPending).
		Where("expires_at > ?", now).
		Count(&n).Error
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *ClubManagerInvitationRepository) UpdateStatusTx(tx *gorm.DB, id int64, status domain.ClubManagerInvitationStatus) error {
	return tx.Model(&domain.ClubManagerInvitation{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *ClubManagerInvitationRepository) ListIncoming(userID int64) ([]domain.ClubManagerInvitation, error) {
	var list []domain.ClubManagerInvitation
	err := r.db.
		Preload("Club").
		Preload("Sender").
		Where("recipient_id = ?", userID).
		Order("created_at DESC, id DESC").
		Find(&list).Error
	return list, err
}

func (r *ClubManagerInvitationRepository) ListOutgoing(userID int64) ([]domain.ClubManagerInvitation, error) {
	var list []domain.ClubManagerInvitation
	err := r.db.
		Preload("Club").
		Preload("Recipient").
		Where("sender_id = ?", userID).
		Order("created_at DESC, id DESC").
		Find(&list).Error
	return list, err
}
