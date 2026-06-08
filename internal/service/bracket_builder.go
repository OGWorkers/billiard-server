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

// Build builds a bracket from participants using standard seeding by Seed.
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

	order := make([]int64, len(participants))
	for i, p := range participants {
		order[i] = p.UserID
	}

	slots := SlotsFromOrder(order, nextPowerOfTwo(len(participants)))
	return b.BuildFromSlots(slots, bracket)
}

// BuildFromSlots builds a bracket from an explicit round-1 slot layout.
// slots length must be a power of two; a 0 entry means a BYE.
func (b *BracketBuilder) BuildFromSlots(slots []int64, bracket domain.Bracket) []domain.Match {
	if len(slots) < 2 {
		return nil
	}
	if bracket.Type == domain.BracketDoubleElimination {
		return b.buildDoubleFromSlots(slots, bracket)
	}
	return b.buildSingleFromSlots(slots, bracket)
}

// SlotsFromOrder maps an ordered participant list (seed order, strongest first)
// to a size-length round-1 slot layout using classic bracket seeding.
// Positions whose seed exceeds the participant count become BYEs (0).
func SlotsFromOrder(order []int64, size int) []int64 {
	positions := buildSeeds(size)
	slots := make([]int64, size)
	n := len(order)
	for i, seed := range positions {
		if seed <= n {
			slots[i] = order[seed-1]
		}
	}
	return slots
}

func (b *BracketBuilder) buildSingleFromSlots(
	slots []int64,
	bracket domain.Bracket,
) []domain.Match {
	size := len(slots)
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

	placeRoundOne(grid[0], slots)
	autoAdvanceByes(grid, rounds)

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

func (b *BracketBuilder) buildDoubleFromSlots(
	slots []int64,
	bracket domain.Bracket,
) []domain.Match {
	size := len(slots)
	wbRounds := int(math.Log2(float64(size)))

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

	placeRoundOne(winners[0], slots)
	autoAdvanceByes(winners, wbRounds)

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

// placeRoundOne fills the first round from the slot layout. Slot position i maps
// to match i/2, player1 (even) or player2 (odd). A 0 slot stays empty (BYE).
func placeRoundOne(roundOne []*domain.Match, slots []int64) {
	for i := 0; i < len(slots); i++ {
		if slots[i] == 0 {
			continue
		}
		uid := slots[i]
		if i%2 == 0 {
			roundOne[i/2].Player1ID = &uid
		} else {
			roundOne[i/2].Player2ID = &uid
		}
	}
}

// autoAdvanceByes resolves genuine round-1 BYE matches and propagates the lone
// player to the next round. Later rounds keep pending until both slots arrive.
func autoAdvanceByes(grid [][]*domain.Match, rounds int) {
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
