package tournament

type TournamentParticipantDTO struct {
	ID        int64   `json:"id"`
	UserID    int64   `json:"userId"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	PhotoURL  *string `json:"photoUrl,omitempty"`
	Seed      int     `json:"seed"`
}
