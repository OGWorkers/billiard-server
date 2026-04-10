package domain

import "time"

type CreateTournament struct {
	ID int64 `json:"id" gorm:"primaryKey"`

	Title       string `json:"title" gorm:"size:255;not null"`
	Description string `json:"description" gorm:"type:text"`

	ClubID int64 `json:"clubId"`

	StartDate time.Time `json:"startDate"`

	CreatedAt time.Time `json:"createdAt"`
}
