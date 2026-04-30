package service

import (
	"billiard-server/internal/domain"
	"math"
	"sort"
)

type BracketBuilder struct {
}

func NewBracketBuilder() *BracketBuilder {
	return &BracketBuilder{}
}

func (b *BracketBuilder) Build(
	participants []domain.TournamentParticipant,
	bracket domain.Bracket,
) []domain.Match {
	if len(participants) < 2 {
		return nil
	}

	sort.Slice(participants, func(i, j int) bool {
		return participants[i].Seed < participants[j].Seed
	})

	size := nextPowerOfTwo(len(participants))
	rounds := int(math.Log2(float64(size)))

	grid := make([][]*domain.Match, rounds)

	for r := 0; r < rounds; r++ {
		matchCount := size >> (r + 1)
		grid[r] = make([]*domain.Match, matchCount)

		for i := 0; i < matchCount; i++ {
			grid[r][i] = &domain.Match{
				BracketID:  bracket.ID,
				Round:      r + 1,
				MatchOrder: i,
				Status:     domain.MatchStatusUpcoming,
				Type:       domain.MatchTypeNormal,
			}
		}
	}

	for r := 0; r < rounds-1; r++ {
		for i := 0; i < len(grid[r]); i++ {
			nextMatch := grid[r+1][i/2]
			grid[r][i].NextMatchID = &nextMatch.ID
		}
	}

	for i := 0; i < len(grid[0]); i++ {
		m := grid[0][i]
		idx1 := i * 2
		idx2 := i*2 + 1

		if idx1 < len(participants) {
			pID := participants[idx1].UserID
			m.Player1ID = &pID
		}
		if idx2 < len(participants) {
			pID := participants[idx2].UserID
			m.Player2ID = &pID
		}
	}

	for r := 0; r < rounds; r++ {
		for i := 0; i < len(grid[r]); i++ {
			m := grid[r][i]

			if m.Player1ID != nil && m.Player2ID == nil {
				m.WinnerID = m.Player1ID
				m.Status = domain.MatchStatusFinished
			} else if m.Player2ID != nil && m.Player1ID == nil {
				m.WinnerID = m.Player2ID
				m.Status = domain.MatchStatusFinished
			}

			if m.WinnerID != nil && r+1 < rounds {
				next := grid[r+1][i/2]
				if i%2 == 0 {
					next.Player1ID = m.WinnerID
				} else {
					next.Player2ID = m.WinnerID
				}
			}
		}
	}

	var result []domain.Match
	for r := 0; r < rounds; r++ {
		for i := 0; i < len(grid[r]); i++ {
			result = append(result, *grid[r][i])
		}
	}

	return result
}
func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}
