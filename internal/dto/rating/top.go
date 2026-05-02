package rating

import "time"

type RatingTopResponse struct {
	ID int64 `json:"id"`

	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`

	PhotoURL *string `json:"photoUrl,omitempty"`

	FirstPlaces  int64 `json:"firstPlaces"`
	SecondPlaces int64 `json:"secondPlaces"`
	ThirdPlaces  int64 `json:"thirdPlaces"`

	Rating        int `json:"rating"`
	Wins          int `json:"wins"`
	MatchesPlayed int `json:"matches"`
	WinsProcent   int `json:"winsProcent"`

	Rank int `json:"rank"`

	// Сумма изменений рейтинга за последние 24 ч (пока есть хотя бы одно событие в окне).
	RecentRatingDelta *int64 `json:"recentRatingDelta,omitempty"`
	// Момент последнего учитываемого изменения (UTC, RFC3339).
	LastRatingChangeAt *time.Time `json:"lastRatingChangeAt,omitempty"`
}
