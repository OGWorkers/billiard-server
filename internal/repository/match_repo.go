package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type MatchRepository struct {
	db *gorm.DB
}

func NewMatchRepository(db *gorm.DB) *MatchRepository {
	return &MatchRepository{db: db}
}

func (r *MatchRepository) ReplaceByBracketID(bracketID int64, matches []domain.Match) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		if err := tx.
			Where("bracket_id = ?", bracketID).
			Delete(&domain.Match{}).Error; err != nil {
			return err
		}

		for i := range matches {
			matches[i].ID = 0
		}

		if len(matches) > 0 {
			if err := tx.
				CreateInBatches(matches, 100).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
