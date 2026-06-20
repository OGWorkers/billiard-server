package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/admin"
)

func ToJuridicalApplicationItem(app *domain.ApplicationJuridical) admin.JuridicalApplicationItem {
	item := admin.JuridicalApplicationItem{
		ID:               app.ID,
		UserID:           app.UserID,
		Status:           string(app.Status),
		Plan:             string(app.Plan),
		OrganizationName: app.OrganizationName,
		OrganizationType: app.OrganizationType,
		OrganizationCode: app.OrganizationCode,
		PayerName:        app.PayerName,
		ClubID:           app.ClubID,
		AdminComment:     app.AdminComment,
		CreatedAt:        app.CreatedAt,
		UpdatedAt:        app.UpdatedAt,
		User: admin.Applicant{
			ID:          app.User.ID,
			FirstName:   app.User.FirstName,
			LastName:    app.User.LastName,
			MiddleName:  app.User.MiddleName,
			Email:       app.User.Email,
			Phone:       app.User.Phone,
			City:        app.User.City,
			CountryCode: app.User.CountryCode,
			Gender:      string(app.User.Gender),
		},
	}
	if app.Club != nil && app.Club.ID != 0 {
		n := app.Club.Name
		item.ClubName = &n
	}
	return item
}
