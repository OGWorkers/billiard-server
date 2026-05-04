package database

import (
	"billiard-server/internal/domain"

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
		&domain.Stats{},
		&domain.ApplicationJuridical{},
		&domain.Announcement{},
		&domain.AnnouncementImage{},
		&domain.ClubManagerInvitation{},
		&domain.Sponsor{},
		&domain.Advertisement{},
	)
}

// RunDataMigrations runs one-off data fixes required after schema migration.
func RunDataMigrations(db *gorm.DB) error {
	if err := MigrateAnnouncementSchema(db); err != nil {
		return err
	}
	return nil
}
