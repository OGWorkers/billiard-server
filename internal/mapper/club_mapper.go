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
		ID:           c.ID,
		Name:         c.Name,
		Country:      c.Country,
		City:         c.City,
		Address:      c.Address,
		ContactPhone: c.ContactPhone,
	}
}

// ToTournamentClubForTournament — город/адрес с филиала, если он есть, иначе с клуба (старые данные).
func ToTournamentClubForTournament(tour *domain.Tournament) tournament.TournamentClubDTO {
	c := tour.Club
	if tour.Branch != nil && tour.Branch.ID != 0 {
		phone := branchContactPhoneOrClub(tour.Branch, &c)
		return tournament.TournamentClubDTO{
			ID:           c.ID,
			Name:         c.Name,
			Country:      c.Country,
			City:         tour.Branch.City,
			Address:      tour.Branch.Address,
			ContactPhone: phone,
		}
	}
	return ToTournamentClub(c)
}

func branchContactPhoneOrClub(branch *domain.ClubBranch, club *domain.Club) *string {
	if branch.ContactPhone != nil && strings.TrimSpace(*branch.ContactPhone) != "" {
		return branch.ContactPhone
	}
	return club.ContactPhone
}

func ToBranchResponse(b *domain.ClubBranch) club.BranchResponse {
	if b == nil {
		return club.BranchResponse{}
	}
	return club.BranchResponse{
		ID:           b.ID,
		ClubID:       b.ClubID,
		IsPrimary:    b.IsPrimary,
		City:         b.City,
		Address:      b.Address,
		ContactPhone: b.ContactPhone,
		Latitude:     b.Latitude,
		Longitude:    b.Longitude,
	}
}
