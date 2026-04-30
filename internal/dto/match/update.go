package match

type UpdateMatchRequest struct {
	Score1 int `json:"score1" binding:"gte=0"`
	Score2 int `json:"score2" binding:"gte=0"`
}
