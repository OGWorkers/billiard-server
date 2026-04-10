package domain

import "time"

type Match struct {
	ID int64 `json:"id" gorm:"primaryKey"`

	TournamentID int64 `json:"tournamentId"`

	Player1ID int64 `json:"player1Id"`
	Player1   User  `gorm:"foreignKey:Player1ID"`

	Player2ID int64 `json:"player2Id"`
	Player2   User  `gorm:"foreignKey:Player2ID"`

	WinnerID *int64 `json:"winnerId"`
	Winner   *User  `gorm:"foreignKey:WinnerID"`

	Round       int `json:"round"`
	TableNumber int `json:"tableNumber"`

	StartDate *time.Time `json:"startDate"`
	EndDate   *time.Time `json:"endDate"`
}
