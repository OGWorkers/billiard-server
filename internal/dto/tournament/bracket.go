package tournament

type BracketResponse struct {
	Rounds     []RoundResponse `json:"rounds"`
	ThirdPlace *MatchResponse  `json:"thirdPlace,omitempty"`
}

type RoundResponse struct {
	Round   int             `json:"round"`
	Matches []MatchResponse `json:"matches"`
}

type MatchResponse struct {
	ID          int64  `json:"id"`
	Player1ID   *int64 `json:"player1Id"`
	Player2ID   *int64 `json:"player2Id"`
	MatchOrder  int    `json:"matchOrder"`
	WinnerID    *int64 `json:"winnerId"`
	Score1      int    `json:"score1"`
	Score2      int    `json:"score2"`
	Type        string `json:"type"`
	NextMatchID *int64 `json:"nextMatchId"`
}
