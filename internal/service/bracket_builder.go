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

	n := len(participants)
	size := nextPowerOfTwo(n)
	rounds := int(math.Log2(float64(size)))
	matchCount := size / 2
	fullMatches := n - matchCount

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
			nextMatch := grid[r+1][i/2]
			grid[r][i].NextMatchID = &nextMatch.ID
		}
	}

	// Pair players sequentially into the first fullMatches matches, then
	// give remaining players solo bye matches. Guarantees no BYE vs BYE.
	for i := 0; i < fullMatches; i++ {
		uid1 := participants[2*i].UserID
		uid2 := participants[2*i+1].UserID
		grid[0][i].Player1ID = &uid1
		grid[0][i].Player2ID = &uid2
	}
	for i := 0; i < n-2*fullMatches; i++ {
		uid := participants[2*fullMatches+i].UserID
		grid[0][fullMatches+i].Player1ID = &uid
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

	return result
}
func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}
