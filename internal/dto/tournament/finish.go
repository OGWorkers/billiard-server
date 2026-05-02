package tournament

type FinishTournamentResponse struct {
	TournamentID int64       `json:"tournamentId"`
	Top1         *PlaceEntry `json:"top1,omitempty"`
	Top2         *PlaceEntry `json:"top2,omitempty"`
	Top3         *PlaceEntry `json:"top3,omitempty"`
}

type PlaceEntry struct {
	UserID    int64  `json:"userId"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}
