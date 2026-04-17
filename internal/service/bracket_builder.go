package service

import (
	"billiard-server/internal/domain"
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

	sort.Slice(participants, func(i, j int) bool {
		return participants[i].Seed < participants[j].Seed
	})

	size := nextPowerOfTwo(len(participants))

	players := make([]*domain.TournamentParticipant, size)
	for i := range participants {
		p := participants[i]
		players[i] = &p
	}

	var (
		matches  []domain.Match
		matchMap       = make(map[int64]*domain.Match)
		matchID  int64 = 1
	)

	var prevRound []*domain.Match

	for i := 0; i < size; i += 2 {

		m := &domain.Match{
			ID:         matchID,
			Round:      1,
			MatchOrder: i / 2,
			BracketID:  bracket.ID,
			Type:       domain.MatchTypeNormal,
			Status:     domain.MatchStatusUpcoming,
		}

		if i < len(players) && players[i] != nil {
			m.Player1ID = &players[i].UserID
		}
		if i+1 < len(players) && players[i+1] != nil {
			m.Player2ID = &players[i+1].UserID
		}

		matches = append(matches, *m)
		matchMap[m.ID] = m
		prevRound = append(prevRound, m)

		matchID++
	}

	round := 2

	for len(prevRound) > 1 {

		var currentRound []*domain.Match

		for i := 0; i < len(prevRound); i += 2 {

			next := &domain.Match{
				ID:         matchID,
				Round:      round,
				MatchOrder: i / 2,
				BracketID:  bracket.ID,
				Type:       domain.MatchTypeNormal,
				Status:     domain.MatchStatusUpcoming,
			}

			if i < len(prevRound) {
				prevRound[i].NextMatchID = &next.ID
			}
			if i+1 < len(prevRound) {
				prevRound[i+1].NextMatchID = &next.ID
			}

			matches = append(matches, *next)
			matchMap[next.ID] = next
			currentRound = append(currentRound, next)

			matchID++
		}

		prevRound = currentRound
		round++
	}

	return matches
}

func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}
