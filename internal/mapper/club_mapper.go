package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/dto/user"
	"strings"
	"time"
)

func ToClubModel(c club.CreateClubRequest, userId int64, createdAt time.Time, lat, lng *float64) *domain.Club {
	return &domain.Club{
		Name:        strings.TrimSpace(c.Name),
		Description: c.Description,
		Managers: []domain.User{
			{ID: userId},
		},
		Country:      strings.TrimSpace(c.Country),
		City:         strings.TrimSpace(c.City),
		Address:      strings.TrimSpace(c.Address),
		Latitude:     lat,
		Longitude:    lng,
		TablesCount:  c.TablesCount,
		ContactPhone: c.ContactPhone,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}
}

func ToClubResponse(c *domain.Club) club.ClubResponse {

	managers := make([]club.ClubManagerDTO, 0, len(c.Managers))

	for _, user := range c.Managers {
		managers = append(managers, ToClubManager(user))
	}

	return club.ClubResponse{
		ID:           c.ID,
		Slug:         c.Slug,
		Name:         c.Name,
		Description:  c.Description,
		PhotoURL:     c.PhotoURL,
		Managers:     managers,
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
		Slug:         c.Slug,
		Name:         c.Name,
		Description:  c.Description,
		PhotoURL:     c.PhotoURL,
		Country:      c.Country,
		City:         c.City,
		Address:      c.Address,
		Latitude:     c.Latitude,
		Longitude:    c.Longitude,
		TablesCount:  c.TablesCount,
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
		ID:      c.ID,
		Name:    c.Name,
		Country: c.Country,
		City:    c.City,
		Address: c.Address,
	}
}
