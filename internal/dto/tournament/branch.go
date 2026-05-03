package tournament

// TournamentBranchDTO — филиал в ответе по турниру.
type TournamentBranchDTO struct {
	ID      int64  `json:"id"`
	ClubID  int64  `json:"clubId"`
	City    string `json:"city"`
	Address string `json:"address"`

	ContactPhone *string `json:"contactPhone,omitempty"`
}
