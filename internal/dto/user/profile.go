package user

import "time"

type UserProfileResponse struct {
	ID int64 `json:"id"`

	Type       string `json:"type"`
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	MiddleName string `json:"middleName,omitempty"`

	PhotoURL *string `json:"photoUrl,omitempty"`

	BirthDate *time.Time `json:"birthDate"`

	// Только если владелец включил показ в настройках; иначе поля отсутствуют в JSON.
	Email *string `json:"email,omitempty"`
	Phone *string `json:"phone,omitempty"`

	Gender  string `json:"gender"`
	Country string `json:"country"`
	City    string `json:"city"`

	Clubs []UserClubResponse `json:"clubs,omitempty"`

	Ratings []UserRatingResponse `json:"ratings,omitempty"`

	Subscription *SubscriptionResponse `json:"subscription,omitempty"`
}

type SubscriptionResponse struct {
	Status   string `json:"status"`
	IsActive bool   `json:"isActive"`

	TrialEndsAt *time.Time `json:"trialEndsAt,omitempty"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	DaysLeft    *int       `json:"daysLeft,omitempty"`

	OrganizationName string `json:"organizationName,omitempty"`
	OrganizationType string `json:"organizationType,omitempty"`
	OrganizationCode string `json:"organizationCode,omitempty"`
}
