package database

import (
	"errors"

	"billiard-server/internal/domain"
	"billiard-server/internal/pkg/slug"

	"gorm.io/gorm"
)

func SeedDefaults(db *gorm.DB) error {
	if err := seedRatingCategories(db); err != nil {
		return err
	}

	if err := backfillSlugs(db); err != nil {
		return err
	}

	if err := migrateClubManagerInvitationStatuses(db); err != nil {
		return err
	}

	if err := seedSiteContactSettings(db); err != nil {
		return err
	}

	if err := seedSubscriptionPaymentSettings(db); err != nil {
		return err
	}

	return nil
}

// migrateClubManagerInvitationStatuses — accepted → approved (единая терминология статусов).
func migrateClubManagerInvitationStatuses(db *gorm.DB) error {
	return db.Exec(`UPDATE club_manager_invitations SET status = 'approved' WHERE status = 'accepted'`).Error
}

// backfillSlugs — однократно заполняет пустые slug у уже существующих записей
// после добавления колонки. Уникальный индекс в БД защищает от коллизий
// внутри одного прогона и при гонках.
func backfillSlugs(db *gorm.DB) error {
	if err := backfillTournamentSlugs(db); err != nil {
		return err
	}
	if err := backfillClubSlugs(db); err != nil {
		return err
	}
	if err := backfillAnnouncementSlugs(db); err != nil {
		return err
	}
	return nil
}

func backfillTournamentSlugs(db *gorm.DB) error {
	var rows []domain.Tournament
	if err := db.
		Select("id", "title", "slug").
		Where("slug IS NULL OR slug = ''").
		Find(&rows).Error; err != nil {
		return err
	}

	for _, row := range rows {
		s, err := slug.EnsureUnique(row.Title, func(c string) (bool, error) {
			var n int64
			err := db.Model(&domain.Tournament{}).Where("slug = ?", c).Count(&n).Error
			return n > 0, err
		})
		if err != nil {
			return err
		}
		if err := db.Model(&domain.Tournament{}).Where("id = ?", row.ID).Update("slug", s).Error; err != nil {
			return err
		}
	}
	return nil
}

func backfillClubSlugs(db *gorm.DB) error {
	var rows []domain.Club
	if err := db.
		Select("id", "name", "slug").
		Where("slug IS NULL OR slug = ''").
		Find(&rows).Error; err != nil {
		return err
	}

	for _, row := range rows {
		s, err := slug.EnsureUnique(row.Name, func(c string) (bool, error) {
			var n int64
			err := db.Model(&domain.Club{}).Where("slug = ?", c).Count(&n).Error
			return n > 0, err
		})
		if err != nil {
			return err
		}
		if err := db.Model(&domain.Club{}).Where("id = ?", row.ID).Update("slug", s).Error; err != nil {
			return err
		}
	}
	return nil
}

func backfillAnnouncementSlugs(db *gorm.DB) error {
	var rows []domain.Announcement
	if err := db.
		Select("id", "title", "slug").
		Where("slug IS NULL OR slug = ''").
		Find(&rows).Error; err != nil {
		return err
	}

	for _, row := range rows {
		s, err := slug.EnsureUnique(row.Title, func(c string) (bool, error) {
			var n int64
			err := db.Model(&domain.Announcement{}).Where("slug = ?", c).Count(&n).Error
			return n > 0, err
		})
		if err != nil {
			return err
		}
		if err := db.Model(&domain.Announcement{}).Where("id = ?", row.ID).Update("slug", s).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedSubscriptionPaymentSettings(db *gorm.DB) error {
	var settings domain.SubscriptionPaymentSettings

	err := db.First(&settings, domain.SubscriptionPaymentSettingsID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return db.Create(&domain.SubscriptionPaymentSettings{
			ID:           domain.SubscriptionPaymentSettingsID,
			QRImageURL:   "/static/uploads/subscription-qr.png",
			Amount:       5000,
			Currency:     "KZT",
			PeriodMonths: 1,
			Instructions: "Отсканируйте QR в приложении Kaspi и переведите указанную сумму.",
		}).Error
	}
	if err != nil {
		return err
	}

	if settings.PeriodMonths <= 0 {
		return db.Model(&domain.SubscriptionPaymentSettings{}).
			Where("id = ?", domain.SubscriptionPaymentSettingsID).
			Update("period_months", 1).Error
	}

	return nil
}

func seedSiteContactSettings(db *gorm.DB) error {
	var settings domain.SiteContactSettings

	err := db.First(&settings, domain.SiteContactSettingsID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return db.Create(&domain.SiteContactSettings{
			ID:          domain.SiteContactSettingsID,
			TelegramURL: strPtr("https://t.me/billiard_support"),
			WhatsAppURL: strPtr("https://wa.me/77000000000"),
			Phone:       strPtr("+7 (700) 000-00-00"),
			Email:       strPtr("support@billiard.kz"),
		}).Error
	}

	return err
}

func strPtr(s string) *string {
	return &s
}

func seedRatingCategories(db *gorm.DB) error {
	var category domain.RatingCategory

	err := db.Where("code = ?", "general").First(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return db.Create(&domain.RatingCategory{
			Code:        "general",
			Name:        "Общий",
			Description: "Общий рейтинг",
		}).Error
	}

	return err
}

