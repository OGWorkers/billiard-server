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

				if err := tx.Model(&domain.Match{}).
					Where("id = ?", old.ID).
					Updates(map[string]interface{}{
						"player1_id":          m.Player1ID,
						"player2_id":          m.Player2ID,
						"winner_id":           m.WinnerID,
						"type":                m.Type,
						"status":              m.Status,
						"player1_score":       m.Player1Score,
						"player2_score":       m.Player2Score,
						"next_match_id":       nil,
						"next_loser_match_id": nil,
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

func (r *MatchRepository) GetByBracketID(bracketID int64) ([]domain.Match, error) {
	var matches []domain.Match
	err := r.db.Where("bracket_id = ?", bracketID).Find(&matches).Error
	return matches, err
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

func (r *MatchRepository) UpdateRoutingLinks(matchID int64, nextMatchID *int64, nextLoserMatchID *int64) error {
	updates := map[string]interface{}{
		"next_match_id":       nextMatchID,
		"next_loser_match_id": nextLoserMatchID,
	}
	return r.db.Model(&domain.Match{}).Where("id = ?", matchID).Updates(updates).Error
}

func (r *MatchRepository) AssignPlayerToMatch(matchID int64, playerID int64) error {
	match, err := r.GetByID(matchID)
	if err != nil {
		return err
	}
	if match.Status == domain.MatchStatusFinished {
		return nil
	}

	updates := map[string]interface{}{}
	if match.Player1ID != nil && *match.Player1ID == playerID {
		return nil
	}
	if match.Player2ID != nil && *match.Player2ID == playerID {
		return nil
	}
	if match.Player1ID == nil {
		updates["player1_id"] = playerID
	} else if match.Player2ID == nil {
		updates["player2_id"] = playerID
	} else {
		return nil
	}

	return r.UpdateScores(matchID, updates)
}

func (r *MatchRepository) GetByNextMatchID(nextMatchID int64) ([]domain.Match, error) {
	var matches []domain.Match
	err := r.db.Where("next_match_id = ?", nextMatchID).Find(&matches).Error
	return matches, err
}

func (r *MatchRepository) GetByBracketTypeRoundOrder(
	bracketID int64,
	matchType domain.MatchType,
	round int,
	order int,
) (*domain.Match, error) {
	var match domain.Match
	err := r.db.
		Where("bracket_id = ? AND type = ? AND round = ? AND match_order = ?", bracketID, matchType, round, order).
		First(&match).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &match, nil
}

func (r *MatchRepository) ReplaceDoubleEliminationMatches(bracketID int64, newMatches []domain.Match) error {
	return r.ReplaceByBracketID(bracketID, newMatches)
}
