package tournament

// This is fields of club (+ телефон площадки при турнире на филиале).
type TournamentClubDTO struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country"`
	City    string `json:"city"`
	Address string `json:"address"`

	// ContactPhone — для турнира на филиале: телефон филиала; иначе телефон клуба / nil.
	ContactPhone *string `json:"contactPhone,omitempty"`
}
