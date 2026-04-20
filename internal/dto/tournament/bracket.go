package tournament

import "billiard-server/internal/dto/match"

type BracketResponse struct {
	Type        string               `json:"type"`
	MatchesRule string               `json:"matchesRule"`
	TargetValue int                  `json:"targetValue"`
	Rounds      []RoundResponse      `json:"rounds"`
	ThirdPlace  *match.MatchResponse `json:"thirdPlace,omitempty"`
}

type RoundResponse struct {
	Round   int                   `json:"round"`
	Matches []match.MatchResponse `json:"matches"`
}
