package database

import (
	"errors"

	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

func SeedDefaults(db *gorm.DB) error {
	if err := seedRatingCategories(db); err != nil {
		return err
	}

	if err := seedStats(db); err != nil {
		return err
	}

	return nil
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

func seedStats(db *gorm.DB) error {
	var stats domain.Stats

	err := db.Where("id = ?", 1).First(&stats).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return db.Create(&domain.Stats{
			ID:          1,
			Users:       0,
			Clubs:       0,
			Tournaments: 0,
		}).Error
	}

	return err
}
