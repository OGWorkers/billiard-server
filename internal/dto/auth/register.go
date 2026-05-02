package auth_dto

import "time"

type RegisterRequest struct {
	UserType string `json:"userType" binding:"required"`

	FirstName  string `json:"firstName" binding:"required"`
	LastName   string `json:"lastName" binding:"required"`
	MiddleName string `json:"middleName"`

	BirthDate *time.Time `json:"birthDate"`

	// Для физлиц не обязателен; если указан — формат email.
	Email string `json:"email" binding:"omitempty,email"`
	Phone string `json:"phone" binding:"required"`

	Gender      string `json:"gender" binding:"required"`
	CountryCode string `json:"countryCode" binding:"required"`
	City        string `json:"city" binding:"required"`

	OrganizationName string `json:"organizationName"`
	OrganizationCode string `json:"organizationCode"`
	OrganizationType string `json:"organizationType"`
	ClubID           *int64 `json:"clubId"`

	Password string `json:"password" binding:"required,min=6"`
}
