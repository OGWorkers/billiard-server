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

func (b *BracketBuilder) Build(participants []domain.TournamentParticipant, bracket domain.Bracket) []domain.Match {

	sort.Slice(participants, func(i, j int) bool {
		return participants[i].Seed < participants[j].Seed
	})

	size := nextPowerOfTwo(len(participants))

	players := make([]*domain.TournamentParticipant, size)

	for i := range participants {
		p := participants[i]
		players[i] = &p
	}

	var matches []domain.Match

	matchID := int64(1)

	var prevRound []domain.Match

	for i := 0; i < size; i += 2 {

		m := domain.Match{
			ID:           matchID,
			Round:        1,
			MatchOrder:   i / 2,
			BracketID:    bracket.ID,
			TournamentID: bracket.TournamentID,
			Type:         domain.MatchTypeNormal,
		}

		if i < len(participants) {
			m.Player1ID = &participants[i].UserID
		}
		if i+1 < len(participants) {
			m.Player2ID = &participants[i+1].UserID
		}

		matches = append(matches, m)
		prevRound = append(prevRound, m)
		matchID++
	}

	round := 2

	for len(prevRound) > 1 {

		var currentRound []domain.Match

		for i := 0; i < len(prevRound); i += 2 {

			m := domain.Match{
				ID:           matchID,
				Round:        round,
				MatchOrder:   i / 2,
				BracketID:    bracket.ID,
				TournamentID: bracket.TournamentID,
				Type:         domain.MatchTypeNormal,
			}

			prevRound[i].NextMatchID = &m.ID
			prevRound[i+1].NextMatchID = &m.ID

			matches = append(matches, m)
			currentRound = append(currentRound, m)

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
