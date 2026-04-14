package tournament

type TournamentParticipantDTO struct {
	UserID    int64   `json:"userId"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	PhotoURL  *string `json:"photoUrl,omitempty"`
}
