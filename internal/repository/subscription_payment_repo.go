package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type SubscriptionPaymentRepository struct {
	db *gorm.DB
}

func NewSubscriptionPaymentRepository(db *gorm.DB) *SubscriptionPaymentRepository {
	return &SubscriptionPaymentRepository{db: db}
}

func (r *SubscriptionPaymentRepository) Get() (*domain.SubscriptionPaymentSettings, error) {
	var settings domain.SubscriptionPaymentSettings
	err := r.db.First(&settings, domain.SubscriptionPaymentSettingsID).Error
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

func (r *SubscriptionPaymentRepository) Update(updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = gorm.Expr("NOW()")
	return r.db.Model(&domain.SubscriptionPaymentSettings{}).
		Where("id = ?", domain.SubscriptionPaymentSettingsID).
		Updates(updates).Error
}
