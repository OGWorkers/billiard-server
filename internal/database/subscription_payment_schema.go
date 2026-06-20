package database

import "gorm.io/gorm"

// MigrateSubscriptionPaymentPeriod добавляет period_months и заполняет значение по умолчанию.
func MigrateSubscriptionPaymentPeriod(db *gorm.DB) error {
	if err := db.Exec(`
		ALTER TABLE subscription_payment_settings
		ADD COLUMN IF NOT EXISTS period_months INTEGER NOT NULL DEFAULT 1
	`).Error; err != nil {
		return err
	}

	if err := db.Exec(`
		UPDATE subscription_payment_settings
		SET period_months = 1
		WHERE period_months IS NULL OR period_months <= 0
	`).Error; err != nil {
		return err
	}

	// period_label больше не хранится в БД — значение вычисляется по period_months.
	// Удаляем устаревшую NOT NULL колонку, иначе вставка новой строки падает.
	return db.Exec(`
		ALTER TABLE subscription_payment_settings
		DROP COLUMN IF EXISTS period_label
	`).Error
}
