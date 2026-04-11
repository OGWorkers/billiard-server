package tournament

type CreateTournamentRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`

	ClubID int64 `json:"clubId"`
}
