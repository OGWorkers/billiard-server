package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/dto/user"
	"time"
)

func ToClubModel(c club.CreateClubRequest, createdAt time.Time) *domain.Club {
	managers := make([]domain.User, 1)
	managers = append(managers, c.Manager)
	return &domain.Club{
		Name:         c.Name,
		Description:  c.Description,
		Managers:     managers,
		Country:      c.Country,
		City:         c.City,
		Address:      c.Address,
		Latitude:     c.Latitude,
		Longitude:    c.Longitude,
		TablesCount:  c.TablesCount,
		ContactPhone: c.ContactPhone,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}
}

func ToClubResponse(c *domain.Club) club.ClubResponse {
	return club.ClubResponse{
		ID:           c.ID,
		Name:         c.Name,
		Description:  c.Description,
		PhotoURL:     c.PhotoURL,
		Managers:     c.Managers,
		Country:      c.Country,
		City:         c.City,
		Address:      c.Address,
		Latitude:     c.Latitude,
		Longitude:    c.Longitude,
		TablesCount:  c.TablesCount,
		ContactPhone: c.ContactPhone,
	}
}

func ToClubList(c *domain.Club) club.ClubListResponse {
	return club.ClubListResponse{
		ID:           c.ID,
		Name:         c.Name,
		Description:  c.Description,
		PhotoURL:     c.PhotoURL,
		Country:      c.Country,
		City:         c.City,
		Address:      c.Address,
		Latitude:     c.Latitude,
		Longitude:    c.Longitude,
		ContactPhone: c.ContactPhone,
	}
}

func ToUserClub(c domain.Club) user.UserClubResponse {
	return user.UserClubResponse{
		ID:       c.ID,
		Name:     c.Name,
		PhotoURL: c.PhotoURL,
	}
}

func ToTournamentClub(c domain.Club) tournament.TournamentClubDTO {
	return tournament.TournamentClubDTO{
		Name:    c.Name,
		Country: c.Country,
		City:    c.City,
	}
}
