package user

import "time"

type MySubscriptionResponse struct {
	Status      string     `json:"status"`
	IsActive    bool       `json:"isActive"`
	CanPay      bool       `json:"canPay"`
	PaymentFlow string     `json:"paymentFlow,omitempty"`
	TrialEndsAt *time.Time `json:"trialEndsAt,omitempty"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	DaysLeft    *int       `json:"daysLeft,omitempty"`

	OrganizationName string `json:"organizationName,omitempty"`
	OrganizationType string `json:"organizationType,omitempty"`
	OrganizationCode string `json:"organizationCode,omitempty"`

	ApplicationStatus string `json:"applicationStatus,omitempty"`
	ApplicationPlan   string `json:"applicationPlan,omitempty"`
	AdminComment      string `json:"adminComment,omitempty"`
}

type MyApplicationResponse struct {
	ID               int64     `json:"id"`
	Status           string    `json:"status"`
	Plan             string    `json:"plan,omitempty"`
	OrganizationName string    `json:"organizationName"`
	OrganizationType string    `json:"organizationType"`
	OrganizationCode string    `json:"organizationCode"`
	PayerName        string    `json:"payerName,omitempty"`
	ClubID           *int64    `json:"clubId,omitempty"`
	AdminComment     string    `json:"adminComment,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}
