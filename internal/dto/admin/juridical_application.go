package admin

import "time"

// JuridicalApplicationItem — заявка на статус юрлица для админки (camelCase для фронта).
type JuridicalApplicationItem struct {
	ID                 int64     `json:"id"`
	UserID             int64     `json:"userId"`
	Status             string    `json:"status"`
	Plan               string    `json:"plan,omitempty"`
	SubscriptionStatus string    `json:"subscriptionStatus,omitempty"`
	OrganizationName   string    `json:"organizationName"`
	OrganizationType string     `json:"organizationType"`
	OrganizationCode string     `json:"organizationCode"`
	PayerName        string     `json:"payerName,omitempty"`
	ClubID           *int64     `json:"clubId"`
	ClubName         *string    `json:"clubName,omitempty"`
	AdminComment     string     `json:"adminComment,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	User             Applicant  `json:"user"`
}

// Applicant — срез полей пользователя для модерации (без хеша пароля и лишнего).
type Applicant struct {
	ID          int64   `json:"id"`
	FirstName   string  `json:"firstName"`
	LastName    string  `json:"lastName"`
	MiddleName  string  `json:"middleName"`
	Email       *string `json:"email"`
	Phone       string  `json:"phone"`
	City        string  `json:"city"`
	CountryCode string  `json:"countryCode"`
	Gender      string  `json:"gender"`
}
