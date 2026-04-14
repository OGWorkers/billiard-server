package user

type UserRatingResponse struct {
	Category     string
	FirstPlaces  int64 `gorm:"default:0"`
	SecondPlaces int64 `gorm:"default:0"`
	ThirdPlaces  int64 `gorm:"default:0"`

	Rating int64 `json:"rating"`

	MatchesPlayed int64 `json:"matchesPlayed"`
	Losses        int64 `gorm:"default:0"`
	Wins          int64 `json:"wins"`
	WinsProcent   int64 `json:"winsProcent"`
}
