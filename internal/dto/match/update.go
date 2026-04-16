package match

type UpdateMatchRequest struct {
	Score1 int `json:"score1" binding:"required"`
	Score2 int `json:"score2" binding:"required"`
}
