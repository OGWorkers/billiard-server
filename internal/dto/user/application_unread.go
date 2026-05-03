package user

type ApplicationUnreadSummaryResponse struct {
	MyApplicationsUnread int64                  `json:"myApplicationsUnread"`
	Organizer            []OrganizerUnreadEntry `json:"organizer"`
}

type OrganizerUnreadEntry struct {
	TournamentID int64 `json:"tournamentId"`
	UnreadCount  int64 `json:"unreadCount"`
}

type MarkApplicationSeenRequest struct {
	Scope        string `json:"scope" binding:"required"`
	TournamentID *int64 `json:"tournamentId"`
}
