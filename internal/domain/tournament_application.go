package domain

import "time"

type TournamentApplication struct {
	ID int64 `gorm:"primaryKey"`

	TournamentID int64 `gorm:"index;uniqueIndex:uniq_tournament_user_app"`
	UserID       int64 `gorm:"index;uniqueIndex:uniq_tournament_user_app"`

	FirstName   string
	LastName    string
	MiddleName  string
	BirthDate   *time.Time
	Email       string
	Phone       string
	Gender      string
	CountryCode string
	City        string
	Bio         string `gorm:"type:text"`

	Status    ApplicationStatus `gorm:"index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ApplicationStatus string

const (
	ApplicationStatusPending   ApplicationStatus = "pending"
	ApplicationStatusApproved  ApplicationStatus = "approved"
	ApplicationStatusRejected  ApplicationStatus = "rejected"
	ApplicationStatusCancelled ApplicationStatus = "cancelled"
)

// IsValidOrganizerApplicationDecision — смена статуса организатором (PATCH status).
func IsValidOrganizerApplicationDecision(s ApplicationStatus) bool {
	switch s {
	case ApplicationStatusApproved, ApplicationStatusRejected:
		return true
	default:
		return false
	}
}
