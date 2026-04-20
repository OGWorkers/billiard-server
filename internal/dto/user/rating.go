package user

type UserRatingResponse struct {
	Category string `json:"category"`

	Rank int `json:"rank"`

	FirstPlaces  int64 `json:"firstPlaces"`
	SecondPlaces int64 `json:"secondPlaces"`
	ThirdPlaces  int64 `json:"thirdPlaces"`

	Rating int64 `json:"rating"`

	MatchesPlayed int64 `json:"matchesPlayed"`
	Losses        int64 `json:"losses"`
	Wins          int64 `json:"wins"`
	WinsProcent   int64 `json:"winsProcent"`
}
