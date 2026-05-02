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

	if bracket.Type == domain.BracketDoubleElimination {
		return b.buildDoubleElimination(participants, bracket)
	}

	return b.buildSingleElimination(participants, bracket)
}

func (b *BracketBuilder) buildSingleElimination(
	participants []domain.TournamentParticipant,
	bracket domain.Bracket,
) []domain.Match {

	n := len(participants)
	size := nextPowerOfTwo(n)
	rounds := int(math.Log2(float64(size)))

	grid := make([][]*domain.Match, rounds)

	for r := 0; r < rounds; r++ {
		count := size >> (r + 1)
		grid[r] = make([]*domain.Match, count)

		for i := 0; i < count; i++ {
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
			_ = grid[r+1][i/2]
		}
	}

	// Classic tree-based bracket seeding by bracket positions.
	// Missing seeds (seed > n) become BYE (nil player).
	seedToUserID := make(map[int]int64, n)
	for i := 0; i < n; i++ {
		seedToUserID[i+1] = participants[i].UserID
	}

	positions := buildSeeds(size)
	for i, seed := range positions {
		if uid, ok := seedToUserID[seed]; ok {
			uidCopy := uid
			if i%2 == 0 {
				grid[0][i/2].Player1ID = &uidCopy
			} else {
				grid[0][i/2].Player2ID = &uidCopy
			}
		}
	}

	// Auto-win only genuine R1 bye matches. Later rounds may have one slot
	// already filled by a bye winner and the other still TBD — those must
	// not be auto-won at build time.
	for r := 0; r < rounds; r++ {
		for i := 0; i < len(grid[r]); i++ {
			m := grid[r][i]

			if r == 0 {
				if m.Player1ID != nil && m.Player2ID == nil {
					m.WinnerID = m.Player1ID
					m.Status = domain.MatchStatusFinished
				} else if m.Player2ID != nil && m.Player1ID == nil {
					m.WinnerID = m.Player2ID
					m.Status = domain.MatchStatusFinished
				}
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
	if bracket.HasThirdPlace && rounds >= 2 {
		result = append(result, domain.Match{
			BracketID:  bracket.ID,
			Round:      1,
			MatchOrder: 0,
			Status:     domain.MatchStatusUpcoming,
			Type:       domain.MatchTypeThirdPlace,
		})
	}

	return result
}

func (b *BracketBuilder) buildDoubleElimination(
	participants []domain.TournamentParticipant,
	bracket domain.Bracket,
) []domain.Match {
	n := len(participants)
	size := nextPowerOfTwo(n)
	wbRounds := int(math.Log2(float64(size)))

	// Winners bracket has the same round structure as single elimination.
	winners := make([][]*domain.Match, wbRounds)
	for r := 0; r < wbRounds; r++ {
		count := size >> (r + 1)
		winners[r] = make([]*domain.Match, count)
		for i := 0; i < count; i++ {
			winners[r][i] = &domain.Match{
				BracketID:  bracket.ID,
				Round:      r + 1,
				MatchOrder: i,
				Status:     domain.MatchStatusUpcoming,
				Type:       domain.MatchTypeWinners,
			}
		}
	}

	seedToUserID := make(map[int]int64, n)
	for i := 0; i < n; i++ {
		seedToUserID[i+1] = participants[i].UserID
	}
	positions := buildSeeds(size)
	for i, seed := range positions {
		if uid, ok := seedToUserID[seed]; ok {
			uidCopy := uid
			if i%2 == 0 {
				winners[0][i/2].Player1ID = &uidCopy
			} else {
				winners[0][i/2].Player2ID = &uidCopy
			}
		}
	}

	// Auto-progress only genuine WB round-1 BYE matches.
	// Later WB rounds may temporarily contain one participant and one empty slot.
	// They must stay pending until an actual opponent arrives.
	for r := 0; r < wbRounds; r++ {
		for i := 0; i < len(winners[r]); i++ {
			m := winners[r][i]
			if r == 0 {
				if m.Player1ID != nil && m.Player2ID == nil {
					m.WinnerID = m.Player1ID
					m.Status = domain.MatchStatusFinished
				} else if m.Player2ID != nil && m.Player1ID == nil {
					m.WinnerID = m.Player2ID
					m.Status = domain.MatchStatusFinished
				}
			}

			if m.WinnerID != nil && r+1 < wbRounds {
				next := winners[r+1][i/2]
				if i%2 == 0 {
					next.Player1ID = m.WinnerID
				} else {
					next.Player2ID = m.WinnerID
				}
			}
		}
	}

	// LB round counts are deterministic from WB rounds.
	// Example: WB rounds=4 -> LB rounds counts [4,4,2,2,1,1].
	losers := b.buildLosersRounds(wbRounds, bracket.ID)

	grandFinal := &domain.Match{
		BracketID:  bracket.ID,
		Round:      1,
		MatchOrder: 0,
		Status:     domain.MatchStatusUpcoming,
		Type:       domain.MatchTypeFinal,
	}
	grandFinalReset := &domain.Match{
		BracketID:  bracket.ID,
		Round:      2,
		MatchOrder: 0,
		Status:     domain.MatchStatusUpcoming,
		Type:       domain.MatchTypeFinal,
	}

	var result []domain.Match
	for r := 0; r < wbRounds; r++ {
		for i := 0; i < len(winners[r]); i++ {
			result = append(result, *winners[r][i])
		}
	}
	for r := 0; r < len(losers); r++ {
		for i := 0; i < len(losers[r]); i++ {
			result = append(result, *losers[r][i])
		}
	}
	result = append(result, *grandFinal, *grandFinalReset)

	return result
}

func (b *BracketBuilder) buildLosersRounds(
	wbRounds int,
	bracketID int64,
) [][]*domain.Match {
	if wbRounds <= 1 {
		return nil
	}

	lbRounds := make([][]*domain.Match, 0, 2*(wbRounds-1))
	for lbRound := 1; lbRound <= 2*(wbRounds-1); lbRound++ {
		k := (lbRound + 1) / 2
		count := 1 << (wbRounds - k - 1)
		if count < 1 {
			count = 1
		}
		round := make([]*domain.Match, count)
		for i := 0; i < count; i++ {
			round[i] = &domain.Match{
				BracketID:  bracketID,
				Round:      lbRound,
				MatchOrder: i,
				Status:     domain.MatchStatusUpcoming,
				Type:       domain.MatchTypeLosers,
			}
		}
		lbRounds = append(lbRounds, round)
	}

	return lbRounds
}
func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}

func buildSeeds(n int) []int {
	if n == 1 {
		return []int{1}
	}

	prev := buildSeeds(n / 2)
	res := make([]int, 0, n)

	for _, p := range prev {
		res = append(res, p)
		res = append(res, n+1-p)
	}

	return res
}
