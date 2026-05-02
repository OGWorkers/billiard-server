package user

import "billiard-server/internal/pkg/jsontypes"

type ApplicationRequest struct {
	OrganizationName string `json:"organizationName" binding:"required"`
	OrganizationCode string `json:"organizationCode" binding:"required"`
	OrganizationType string `json:"organizationType" binding:"required"`
	// clubId или club — число или строка с числом; если заданы оба, приоритет у clubId.
	ClubID jsontypes.OptionalClubID `json:"clubId"`
	Club   jsontypes.OptionalClubID `json:"club"`

	// Данные заявителя (попадают в профиль и в ответ админки; для физлица при подаче заявки на юрлицо).
	MiddleName  string `json:"middleName"`
	Email       string `json:"email" binding:"omitempty,email"`
	City        string `json:"city"`
	CountryCode string `json:"countryCode"`
	Gender      string `json:"gender" binding:"omitempty,oneof=male female"`
}
