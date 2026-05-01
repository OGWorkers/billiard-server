package user

type ApplicationRequest struct {
	OrganizationName string `json:"organizationName" binding:"required"`
	OrganizationCode string `json:"organizationCode" binding:"required"`
	OrganizationType string `json:"organizationType" binding:"required"`
	ClubID           *int64 `json:"clubId"`
}
