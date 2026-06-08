package tournament

import "billiard-server/internal/dto/match"

type BracketResponse struct {
	Type          string `json:"type"`
	MatchesRule   string `json:"matchesRule"`
	TargetValue   int    `json:"targetValue"`
	HasThirdPlace bool   `json:"hasThirdPlace"`

	// single elimination
	Rounds     []RoundResponse      `json:"rounds,omitempty"`
	ThirdPlace *match.MatchResponse `json:"thirdPlace,omitempty"`

	// double elimination
	WinnersRounds   []RoundResponse      `json:"winnersRounds,omitempty"`
	LosersRounds    []RoundResponse      `json:"losersRounds,omitempty"`
	GrandFinal      *match.MatchResponse `json:"grandFinal,omitempty"`
	GrandFinalReset *match.MatchResponse `json:"grandFinalReset,omitempty"`
	// Backward compatibility for clients still reading "final".
	Final *match.MatchResponse `json:"final,omitempty"`
}

type RoundResponse struct {
	Round   int                   `json:"round"`
	Matches []match.MatchResponse `json:"matches"`
}
