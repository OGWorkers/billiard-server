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

	if bracket.Type == domain.BracketDoubleElimination {
		return b.buildDoubleElimination(participants, bracket)
	}

	return b.buildSingleElimination(participants, bracket)
}

func (b *BracketBuilder) buildSingleElimination(
	participants []domain.TournamentParticipant,
	bracket domain.Bracket,
) []domain.Match {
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

func (b *BracketBuilder) buildDoubleElimination(
	participants []domain.TournamentParticipant,
	bracket domain.Bracket,
) []domain.Match {
	sort.Slice(participants, func(i, j int) bool {
		return participants[i].Seed < participants[j].Seed
	})

	size := nextPowerOfTwo(len(participants))
	k := int(math.Log2(float64(size)))

	if k < 1 {
		return nil
	}

	// Winners bracket: k rounds
	wbGrid := make([][]*domain.Match, k)
	for r := 0; r < k; r++ {
		matchCount := size >> (r + 1)
		wbGrid[r] = make([]*domain.Match, matchCount)
		for i := 0; i < matchCount; i++ {
			wbGrid[r][i] = &domain.Match{
				BracketID:  bracket.ID,
				Round:      r + 1,
				MatchOrder: i,
				Status:     domain.MatchStatusUpcoming,
				Type:       domain.MatchTypeWinners,
			}
		}
	}

	// Losers bracket: 2*(k-1) rounds
	lbRoundsCount := 2 * (k - 1)
	lbGrid := make([][]*domain.Match, lbRoundsCount)
	for r := 0; r < lbRoundsCount; r++ {
		pairIndex := r / 2
		matchCount := size >> (pairIndex + 2)
		if matchCount < 1 {
			matchCount = 1
		}
		lbGrid[r] = make([]*domain.Match, matchCount)
		for i := 0; i < matchCount; i++ {
			lbGrid[r][i] = &domain.Match{
				BracketID:  bracket.ID,
				Round:      r + 1,
				MatchOrder: i,
				Status:     domain.MatchStatusUpcoming,
				Type:       domain.MatchTypeLosers,
			}
		}
	}

	// Grand Final
	gf := &domain.Match{
		BracketID:  bracket.ID,
		Round:      1,
		MatchOrder: 0,
		Status:     domain.MatchStatusUpcoming,
		Type:       domain.MatchTypeFinal,
	}

	// Assign participants to WB R1
	for i := 0; i < len(wbGrid[0]); i++ {
		m := wbGrid[0][i]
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

	// Handle WB byes — propagate through WB only, losers bracket stays empty
	for r := 0; r < k; r++ {
		for i := 0; i < len(wbGrid[r]); i++ {
			m := wbGrid[r][i]
			if m.Player1ID != nil && m.Player2ID == nil {
				m.WinnerID = m.Player1ID
				m.Status = domain.MatchStatusFinished
			} else if m.Player2ID != nil && m.Player1ID == nil {
				m.WinnerID = m.Player2ID
				m.Status = domain.MatchStatusFinished
			}
			if m.WinnerID != nil && r+1 < k {
				next := wbGrid[r+1][i/2]
				if i%2 == 0 {
					next.Player1ID = m.WinnerID
				} else {
					next.Player2ID = m.WinnerID
				}
			}
		}
	}

	var result []domain.Match
	for r := range wbGrid {
		for i := range wbGrid[r] {
			result = append(result, *wbGrid[r][i])
		}
	}
	for r := range lbGrid {
		for i := range lbGrid[r] {
			result = append(result, *lbGrid[r][i])
		}
	}
	result = append(result, *gf)

	return result
}

func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}
