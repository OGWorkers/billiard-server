package repository

import (
	"billiard-server/internal/domain"
	"errors"

	"gorm.io/gorm"
)

type SubscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// GetByUserID возвращает подписку пользователя или nil, если её нет.
func (r *SubscriptionRepository) GetByUserID(userID int64) (*domain.Subscription, error) {
	var sub domain.Subscription
	err := r.db.Where("user_id = ?", userID).First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// UpsertTx создаёт или обновляет подписку пользователя в рамках транзакции.
func (r *SubscriptionRepository) UpsertTx(tx *gorm.DB, sub *domain.Subscription) error {
	var existing domain.Subscription
	err := tx.Where("user_id = ?", sub.UserID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tx.Create(sub).Error
	}
	if err != nil {
		return err
	}
	sub.ID = existing.ID
	return tx.Model(&domain.Subscription{}).Where("id = ?", existing.ID).Updates(map[string]interface{}{
		"status":            sub.Status,
		"organization_name": sub.OrganizationName,
		"organization_type": sub.OrganizationType,
		"organization_code": sub.OrganizationCode,
		"started_at":        sub.StartedAt,
		"trial_ends_at":     sub.TrialEndsAt,
		"expires_at":        sub.ExpiresAt,
	}).Error
}

// UpdateStatus обновляет статус подписки пользователя.
func (r *SubscriptionRepository) UpdateStatus(userID int64, status domain.SubscriptionStatus) error {
	return r.db.Model(&domain.Subscription{}).
		Where("user_id = ?", userID).
		Update("status", status).Error
}
