package repository

import (
	"billiard-server/internal/domain"
	"fmt"

	"gorm.io/gorm"
)

type MatchRepository struct {
	db *gorm.DB
}

func NewMatchRepository(db *gorm.DB) *MatchRepository {
	return &MatchRepository{db: db}
}

func (r *MatchRepository) ReplaceByBracketID(bracketID int64, newMatches []domain.Match) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		var existing []domain.Match
		if err := tx.
			Where("bracket_id = ?", bracketID).
			Find(&existing).Error; err != nil {
			return err
		}

		existingMap := make(map[string]domain.Match)
		for _, m := range existing {
			existingMap[key(m.Round, m.MatchOrder)] = m
		}

		used := make(map[string]bool)

		for i := range newMatches {
			m := &newMatches[i]
			m.BracketID = bracketID

			k := key(m.Round, m.MatchOrder)

			if old, ok := existingMap[k]; ok {
				m.ID = old.ID
				used[k] = true

				if err := tx.Model(&domain.Match{}).
					Where("id = ?", old.ID).
					Updates(map[string]interface{}{
						"player1_id":    m.Player1ID,
						"player2_id":    m.Player2ID,
						"winner_id":     m.WinnerID,
						"type":          m.Type,
						"status":        m.Status,
						"player1_score": m.Player1Score,
						"player2_score": m.Player2Score,
					}).Error; err != nil {
					return err
				}

			} else {
				m.ID = 0
				if err := tx.Create(m).Error; err != nil {
					return err
				}
			}
		}

		for _, old := range existing {
			k := key(old.Round, old.MatchOrder)
			if !used[k] {
				if err := tx.Delete(&domain.Match{}, old.ID).Error; err != nil {
					return err
				}
			}
		}

		idMap := make(map[string]int64)
		for _, m := range newMatches {
			idMap[key(m.Round, m.MatchOrder)] = m.ID
		}

		for _, m := range newMatches {

			nextRound := m.Round + 1
			nextOrder := m.MatchOrder / 2

			nextID, ok := idMap[key(nextRound, nextOrder)]
			if !ok {
				continue
			}

			if err := tx.Model(&domain.Match{}).
				Where("id = ?", m.ID).
				Update("next_match_id", nextID).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *MatchRepository) GetByID(id int64) (*domain.Match, error) {
	var t domain.Match
	err := r.db.First(&t, id).Error
	return &t, err
}

func (r *MatchRepository) UpdateStatus(matchID int64, status domain.MatchStatus) error {
	return r.db.Model(&domain.Match{}).Where("id = ?", matchID).Update("status", status).Error
}
func (r *MatchRepository) UpdateScores(matchID int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Match{}).Where("id = ?", matchID).Updates(updates).Error
}

func key(round, order int) string {
	return fmt.Sprintf("%d_%d", round, order)
}
