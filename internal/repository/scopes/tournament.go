package scopes

import "gorm.io/gorm"

func ByParticipant(userID int64) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.
			Joins("JOIN tournament_players tp ON tp.tournament_id = tournaments.id").
			Where("tp.user_id = ?", userID)
	}
}
