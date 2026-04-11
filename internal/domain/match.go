package domain

import "time"

type Match struct {
	ID int64 `gorm:"primaryKey"`

	TournamentID int64

	Player1ID int64
	Player1   User `gorm:"foreignKey:Player1ID"`

	Player2ID int64
	Player2   User `gorm:"foreignKey:Player2ID"`

	WinnerID *int64
	Winner   *User `gorm:"foreignKey:WinnerID"`

	Round       int
	TableNumber int

	StartDate *time.Time
	EndDate   *time.Time
}
