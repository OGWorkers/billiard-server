package tournament

import "time"

type CreateTournamentRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ClubID      int64      `json:"clubId"`
	StartDate   *time.Time `json:"startDate"`
	Bracket     *UpdateBracketRequest `json:"bracket"`
}
