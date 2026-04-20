package rating

type RatingTopResponse struct {
	ID int64 `json:"id"`

	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	Rank string `json:"rank"`

	PhotoURL *string `json:"photoUrl,omitempty"`

	Country string `json:"country"`
	City    string `json:"city"`

	Rating       int `json:"rating"`
	Wins         int `json:"wins"`
	MatchesCount int `json:"matches"`
	WinsProcent  int `json:"winsProcent"`
}
