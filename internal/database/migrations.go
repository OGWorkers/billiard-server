package database

import (
	"billiard-server/internal/domain"
	"time"

	"gorm.io/gorm"
)

// AutoMigrateModels applies schema changes for all domain models.
func AutoMigrateModels(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.User{},
		&domain.UserSettings{},
		&domain.Notification{},
		&domain.Club{},
		&domain.ClubBranch{},
		&domain.Tournament{},
		&domain.Match{},
		&domain.TournamentParticipant{},
		&domain.TournamentApplication{},
		&domain.UserApplicationUnreadState{},
		&domain.OrganizerTournamentApplicationSeen{},
		&domain.Bracket{},
		&domain.RatingCategory{},
		&domain.PlayerStats{},
		&domain.RatingChangeEvent{},
		&domain.ApplicationJuridical{},
		&domain.ApplicationClub{},
		&domain.Subscription{},
		&domain.Announcement{},
		&domain.AnnouncementImage{},
		&domain.ClubManagerInvitation{},
		&domain.Sponsor{},
		&domain.Advertisement{},
		&domain.SiteContactSettings{},
		&domain.SubscriptionPaymentSettings{},
	)
}

// RunDataMigrations runs one-off data fixes required after schema migration.
func RunDataMigrations(db *gorm.DB) error {
	if err := MigrateAnnouncementSchema(db); err != nil {
		return err
	}
	if err := GrandfatherJuridicalSubscriptions(db); err != nil {
		return err
	}
	if err := MigrateApplicationStatuses(db); err != nil {
		return err
	}
	if err := MigrateSubscriptionPaymentPeriod(db); err != nil {
		return err
	}
	return nil
}

// MigrateApplicationStatuses переводит устаревший статус pending в pending_review.
func MigrateApplicationStatuses(db *gorm.DB) error {
	return db.Exec(`UPDATE application_juridicals SET status = 'pending_review' WHERE status = 'pending'`).Error
}

// GrandfatherJuridicalSubscriptions выдаёт существующим юр.лицам активную
// бессрочную подписку (без даты окончания), чтобы они не потеряли доступ при
// переходе на подписочную модель.
func GrandfatherJuridicalSubscriptions(db *gorm.DB) error {
	var users []domain.User
	if err := db.Where("type = ?", domain.UserTypeJuridical).Find(&users).Error; err != nil {
		return err
	}

	now := time.Now()
	for _, u := range users {
		var cnt int64
		if err := db.Model(&domain.Subscription{}).Where("user_id = ?", u.ID).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt > 0 {
			continue
		}

		sub := domain.Subscription{
			UserID:           u.ID,
			Status:           domain.SubscriptionActive,
			OrganizationName: u.OrganizationName,
			OrganizationType: u.OrganizationType,
			OrganizationCode: u.OrganizationCode,
			StartedAt:        now,
			// ExpiresAt = nil — бессрочно (grandfather).
		}
		if err := db.Create(&sub).Error; err != nil {
			return err
		}
	}

	return nil
}
