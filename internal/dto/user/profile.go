package user

import "time"

type UserProfileResponse struct {
	ID int64 `json:"id"`

	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	MiddleName string `json:"middleName,omitempty"`

	BirthDate *time.Time `json:"birthDate"`

	PhotoURL *string `json:"photoUrl,omitempty"`

	Email string `json:"email"`
	Phone string `json:"phone"`

	Gender string `json:"gender"`
	City   string `json:"city"`

	Clubs []UserClubResponse `json:"clubs,omitempty"`

	Ratings []UserRatingResponse `json:"ratings,omitempty"`
}
