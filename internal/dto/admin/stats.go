package admin

type AdminStatsResponse struct {
	Users        UsersStats        `json:"users"`
	Clubs        ClubsStats        `json:"clubs"`
	Tournaments  TournamentsStats  `json:"tournaments"`
	Announcments AnnouncmentsStats `json:"announcments"`
}

type UsersStats struct {
	Total      int64 `json:"total"`
	Individual int64 `json:"individual"`
	Juridical  int64 `json:"juridical"`
}

type ClubsStats struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Inactive int64 `json:"inactive"`
}

type TournamentsStats struct {
	Total    int64 `json:"total"`
	Upcoming int64 `json:"upcoming"`
	Ongoing  int64 `json:"ongoing"`
	Finished int64 `json:"finished"`
}

type AnnouncmentsStats struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Inactive int64 `json:"inactive"`
}
