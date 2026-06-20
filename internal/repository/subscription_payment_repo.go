package repository

import (
	"errors"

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

func (r *SubscriptionPaymentRepository) EnsureDefault() error {
	_, err := r.Get()
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	return r.db.Create(&domain.SubscriptionPaymentSettings{
		ID:           domain.SubscriptionPaymentSettingsID,
		QRImageURL:   "/static/uploads/subscription-qr.png",
		Amount:       5000,
		Currency:     "KZT",
		PeriodMonths: 1,
		Instructions: "Отсканируйте QR в приложении Kaspi и переведите указанную сумму.",
	}).Error
}

func (r *SubscriptionPaymentRepository) Update(updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	if err := r.EnsureDefault(); err != nil {
		return err
	}

	updates["updated_at"] = gorm.Expr("NOW()")
	res := r.db.Model(&domain.SubscriptionPaymentSettings{}).
		Where("id = ?", domain.SubscriptionPaymentSettingsID).
		Updates(updates)
	return res.Error
}
