package user

import "time"

type UserUpdateRequest struct {
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	MiddleName string `json:"middleName,omitempty"`

	PhotoURL *string `json:"photoUrl,omitempty"`

	BirthDate *time.Time `json:"birthDate"`

	Email string `json:"email"`
	Phone string `json:"phone"`

	Gender  string `json:"gender"`
	Country string `json:"country"`
	City    string `json:"city"`
}
