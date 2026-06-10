package tournament

import "time"

type CreateApplicationRequest struct {
	TournamentID int64      `json:"tournamentId" binding:"required"`
	FirstName    string     `json:"firstName" binding:"required"`
	LastName     string     `json:"lastName" binding:"required"`
	MiddleName   string     `json:"middleName"`
	BirthDate    *time.Time `json:"birthDate"`
	Email        string     `json:"email" binding:"omitempty,email"`
	Phone        string     `json:"phone" binding:"required"`
	Gender       string     `json:"gender" binding:"required"`
	CountryCode  string     `json:"countryCode" binding:"required"`
	City         string     `json:"city" binding:"required"`
	Bio          string     `json:"bio"`
}

type ApplicationResponse struct {
	ID           int64      `json:"id"`
	TournamentID int64      `json:"tournamentId"`
	TournamentTitle string  `json:"tournamentTitle,omitempty"`
	TournamentSlug  string  `json:"tournamentSlug,omitempty"`
	UserID       int64      `json:"userId"`
	FirstName    string     `json:"firstName"`
	LastName     string     `json:"lastName"`
	MiddleName   string     `json:"middleName,omitempty"`
	BirthDate    *time.Time `json:"birthDate"`
	Email        string     `json:"email"`
	Phone        string     `json:"phone"`
	Gender       string     `json:"gender"`
	CountryCode  string     `json:"countryCode"`
	City         string     `json:"city"`
	Bio          string     `json:"bio"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type UpdateApplicationStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
