package match

type MatchResponse struct {
	ID          int64  `json:"id"`
	Player1ID   *int64 `json:"player1Id"`
	Player2ID   *int64 `json:"player2Id"`
	MatchOrder  int    `json:"matchOrder"`
	WinnerID    *int64 `json:"winnerId"`
	Score1      int    `json:"score1"`
	Score2      int    `json:"score2"`
	Type             string `json:"type"`
	NextMatchID      *int64 `json:"nextMatchId"`
	NextLoserMatchID *int64 `json:"nextLoserMatchId"`
	Status           string `json:"status"`
}
