package tournament

type TournamentRegisterRequest struct {
	TournamentID int64 `json:"tournamentId"`
	UserID       int64 `json:"userId"`
}
