package rating

type RatingTopResponse struct {
	ID int64 `json:"id"`

	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	PhotoURL *string `json:"photoUrl,omitempty"`

	Country string `json:"country"`
	City    string `json:"city"`

	FirstPlaces  int64 `json:"firstPlaces"`
	SecondPlaces int64 `json:"secondPlaces"`
	ThirdPlaces  int64 `json:"thirdPlaces"`

	Rating        int `json:"rating"`
	Wins          int `json:"wins"`
	MatchesPlayed int `json:"matches"`
	WinsProcent   int `json:"winsProcent"`

	Rank int `json:"rank"`
}
