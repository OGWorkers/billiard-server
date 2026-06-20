package mapper

import (
	"encoding/json"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/admin"
	clubdto "billiard-server/internal/dto/club"
)

func parseClubApplicationBranches(raw string) []domain.ClubApplicationBranch {
	if raw == "" {
		return nil
	}
	var branches []domain.ClubApplicationBranch
	if err := json.Unmarshal([]byte(raw), &branches); err != nil {
		return nil
	}
	return branches
}

func ToClubApplicationResponse(app *domain.ApplicationClub) clubdto.ClubApplicationResponse {
	if app == nil {
		return clubdto.ClubApplicationResponse{}
	}
	branches := parseClubApplicationBranches(app.BranchesJSON)
	dtoBranches := make([]clubdto.CreateClubAdditionalBranchRequest, 0, len(branches))
	for _, b := range branches {
		dtoBranches = append(dtoBranches, clubdto.CreateClubAdditionalBranchRequest{
			City:         b.City,
			Address:      b.Address,
			ContactPhone: b.ContactPhone,
			Latitude:     b.Latitude,
			Longitude:    b.Longitude,
		})
	}
	return clubdto.ClubApplicationResponse{
		ID:           app.ID,
		Status:       string(app.Status),
		Name:         app.Name,
		Description:  app.Description,
		CountryCode:  app.CountryCode,
		City:         app.City,
		Address:      app.Address,
		Latitude:     app.Latitude,
		Longitude:    app.Longitude,
		ContactPhone: app.ContactPhone,
		Branches:     dtoBranches,
		ClubID:       app.ClubID,
		AdminComment: app.AdminComment,
		CreatedAt:    app.CreatedAt,
		UpdatedAt:    app.UpdatedAt,
	}
}

func ToClubApplicationItem(app *domain.ApplicationClub) admin.ClubApplicationItem {
	branches := parseClubApplicationBranches(app.BranchesJSON)
	dtoBranches := make([]admin.ClubApplicationBranchItem, 0, len(branches))
	for _, b := range branches {
		dtoBranches = append(dtoBranches, admin.ClubApplicationBranchItem{
			City:         b.City,
			Address:      b.Address,
			ContactPhone: b.ContactPhone,
			Latitude:     b.Latitude,
			Longitude:    b.Longitude,
		})
	}

	item := admin.ClubApplicationItem{
		ID:           app.ID,
		UserID:       app.UserID,
		Status:       string(app.Status),
		Name:         app.Name,
		Description:  app.Description,
		CountryCode:  app.CountryCode,
		City:         app.City,
		Address:      app.Address,
		Latitude:     app.Latitude,
		Longitude:    app.Longitude,
		ContactPhone: app.ContactPhone,
		Branches:     dtoBranches,
		ClubID:       app.ClubID,
		AdminComment: app.AdminComment,
		CreatedAt:    app.CreatedAt,
		UpdatedAt:    app.UpdatedAt,
	}
	if app.User.ID != 0 {
		item.User = admin.Applicant{
			ID:          app.User.ID,
			FirstName:   app.User.FirstName,
			LastName:    app.User.LastName,
			MiddleName:  app.User.MiddleName,
			Email:       app.User.Email,
			Phone:       app.User.Phone,
			City:        app.User.City,
			CountryCode: app.User.CountryCode,
			Gender:      string(app.User.Gender),
		}
	}
	if app.Club != nil && app.Club.ID != 0 {
		n := app.Club.Name
		item.ClubName = &n
	}
	return item
}
