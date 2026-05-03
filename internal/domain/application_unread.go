package domain

import "time"

// UserApplicationUnreadState — snapshot просмотров списков заявок у пользователя.
type UserApplicationUnreadState struct {
	UserID int64 `gorm:"primaryKey"`

	MyApplicationsSeenAt       *time.Time
	ManagerInvitationsSeenAt *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (UserApplicationUnreadState) TableName() string {
	return "user_application_unread_states"
}

// OrganizerTournamentApplicationSeen — когда организатор последний раз открывал заявки турнира.
type OrganizerTournamentApplicationSeen struct {
	UserID       int64 `gorm:"primaryKey"`
	TournamentID int64 `gorm:"primaryKey"`

	SeenAt time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (OrganizerTournamentApplicationSeen) TableName() string {
	return "organizer_tournament_application_seen"
}
