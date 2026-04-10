package domain

import "time"

type Tournament struct {
	ID int64 `json:"id" gorm:"primaryKey"`

	Title       string `json:"title" gorm:"size:255;not null"`
	Description string `json:"description" gorm:"type:text"`

	ClubID int64 `json:"clubId"`
	Club   Club  `json:"club" gorm:"foreignKey:ClubID"`

	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`

	Status TournamentStatus `json:"status" gorm:"type:varchar(20)"`

	Players []User `json:"players,omitempty" gorm:"many2many:tournament_players;"`

	Matches []Match `json:"matches,omitempty" gorm:"foreignKey:TournamentID"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type TournamentStatus string

const (
	TournamentStatusUpcoming TournamentStatus = "upcoming"
	TournamentStatusOngoing  TournamentStatus = "ongoing"
	TournamentStatusFinished TournamentStatus = "finished"
)
