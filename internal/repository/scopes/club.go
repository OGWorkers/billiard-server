package scopes

import "gorm.io/gorm"

func ByManager(userID int64) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.
			Joins("JOIN club_managers cm ON cm.club_id = clubs.id").
			Where("cm.user_id = ?", userID)
	}
}
