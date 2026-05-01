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

func (r *MatchRepository) DeleteByBracketID(bracketID int64) error {
	return r.db.Where("bracket_id = ?", bracketID).Delete(&domain.Match{}).Error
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

func typeKey(t domain.MatchType, round, order int) string {
	return fmt.Sprintf("%s_%d_%d", t, round, order)
}

func (r *MatchRepository) ReplaceDoubleEliminationMatches(bracketID int64, newMatches []domain.Match) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var existing []domain.Match
		if err := tx.Where("bracket_id = ?", bracketID).Find(&existing).Error; err != nil {
			return err
		}

		existingMap := make(map[string]domain.Match)
		for _, m := range existing {
			existingMap[typeKey(m.Type, m.Round, m.MatchOrder)] = m
		}

		used := make(map[string]bool)

		for i := range newMatches {
			m := &newMatches[i]
			m.BracketID = bracketID
			k := typeKey(m.Type, m.Round, m.MatchOrder)

			if old, ok := existingMap[k]; ok {
				m.ID = old.ID
				used[k] = true
				if err := tx.Model(&domain.Match{}).Where("id = ?", old.ID).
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
			k := typeKey(old.Type, old.Round, old.MatchOrder)
			if !used[k] {
				if err := tx.Delete(&domain.Match{}, old.ID).Error; err != nil {
					return err
				}
			}
		}

		idMap := make(map[string]int64)
		wbRoundCounts := map[int]int{}
		lbRoundCounts := map[int]int{}
		maxWBRound := 0
		maxLBRound := 0

		for _, m := range newMatches {
			idMap[typeKey(m.Type, m.Round, m.MatchOrder)] = m.ID
			switch m.Type {
			case domain.MatchTypeWinners:
				wbRoundCounts[m.Round]++
				if m.Round > maxWBRound {
					maxWBRound = m.Round
				}
			case domain.MatchTypeLosers:
				lbRoundCounts[m.Round]++
				if m.Round > maxLBRound {
					maxLBRound = m.Round
				}
			}
		}

		gfID, hasGF := idMap[typeKey(domain.MatchTypeFinal, 1, 0)]

		updateField := func(id int64, field string, value int64) error {
			return tx.Model(&domain.Match{}).Where("id = ?", id).Update(field, value).Error
		}

		// WB → WB (winner path)
		for r := 1; r < maxWBRound; r++ {
			for i := 0; i < wbRoundCounts[r]; i++ {
				currID := idMap[typeKey(domain.MatchTypeWinners, r, i)]
				nextID := idMap[typeKey(domain.MatchTypeWinners, r+1, i/2)]
				if err := updateField(currID, "next_match_id", nextID); err != nil {
					return err
				}
			}
		}

		// WBF → GF (winner)
		if hasGF && maxWBRound > 0 {
			wbfID := idMap[typeKey(domain.MatchTypeWinners, maxWBRound, 0)]
			if err := updateField(wbfID, "next_match_id", gfID); err != nil {
				return err
			}
		}

		// LB → LB (winner path)
		for r := 1; r < maxLBRound; r++ {
			currCount := lbRoundCounts[r]
			nextCount := lbRoundCounts[r+1]
			for i := 0; i < currCount; i++ {
				currID := idMap[typeKey(domain.MatchTypeLosers, r, i)]
				nextOrder := i
				if currCount != nextCount {
					nextOrder = i / 2
				}
				nextID := idMap[typeKey(domain.MatchTypeLosers, r+1, nextOrder)]
				if err := updateField(currID, "next_match_id", nextID); err != nil {
					return err
				}
			}
		}

		// LBF → GF (winner)
		if hasGF && maxLBRound > 0 {
			lbfID := idMap[typeKey(domain.MatchTypeLosers, maxLBRound, 0)]
			if err := updateField(lbfID, "next_match_id", gfID); err != nil {
				return err
			}
		}

		// WB → LB (loser path: next_loser_match_id)
		for r := 1; r <= maxWBRound; r++ {
			lbRound := 1
			if r >= 2 {
				lbRound = 2 * (r - 1)
			}
			for i := 0; i < wbRoundCounts[r]; i++ {
				wbID := idMap[typeKey(domain.MatchTypeWinners, r, i)]
				lbOrder := i
				if r == 1 {
					lbOrder = i / 2
				}
				lbID, ok := idMap[typeKey(domain.MatchTypeLosers, lbRound, lbOrder)]
				if !ok {
					continue
				}
				if err := updateField(wbID, "next_loser_match_id", lbID); err != nil {
					return err
				}
			}
		}

		return nil
	})
}
