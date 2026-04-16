package stats

type StatsResponse struct {
	Users       int64 `json:"users"`
	Clubs       int64 `json:"clubs"`
	Tournaments int64 `json:"tournaments"`
}
