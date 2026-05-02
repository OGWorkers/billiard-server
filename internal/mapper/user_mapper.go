package mapper

import (
	"strings"

	"billiard-server/internal/domain"
	auth_dto "billiard-server/internal/dto/auth"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/repository"
	"time"
)

func nonEmptyStringPtr(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func ToUserModel(req auth_dto.RegisterRequest, passwordHash string, createdAt time.Time, userType domain.UserType) *domain.User {
	return &domain.User{
        Type:         userType,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		MiddleName:   req.MiddleName,
		BirthDate:    req.BirthDate,
		Role:         domain.RoleUser,
		Email:        nonEmptyStringPtr(req.Email),
		Phone:        req.Phone,
		Gender:       domain.Gender(req.Gender),
		CountryCode:  req.CountryCode,
		City:         req.City,
		PasswordHash: passwordHash,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,

		OrganizationName:  req.OrganizationName,
		OrganizationType:  req.OrganizationType,
		OrganizationCode:  req.OrganizationCode,
	}
}

// recentByCategory — снимок изменения рейтинга за окно RecentRatingDeltaWindow (nil = не подставлять).
func ToUserProfile(u domain.User, countryName string, recentByCategory map[int64]repository.RatingRecentAggregate) user.UserProfileResponse {

	clubs := make([]user.UserClubResponse, 0, len(u.Clubs))
	for _, club := range u.Clubs {
		clubs = append(clubs, ToUserClub(club))
	}

	ratings := make([]user.UserRatingResponse, 0, len(u.Stats))

	for _, s := range u.Stats {

		var winRate int64
		if s.MatchesPlayed > 0 {
			winRate = s.Wins * 100 / s.MatchesPlayed
		}

		row := user.UserRatingResponse{
			Category: s.RatingCategory.Name,
			Rank:     s.Rank,

			Rating: s.Rating,

			FirstPlaces:  s.FirstPlaces,
			SecondPlaces: s.SecondPlaces,
			ThirdPlaces:  s.ThirdPlaces,

			MatchesPlayed: s.MatchesPlayed,
			Wins:          s.Wins,
			Losses:        s.Losses,
			WinsProcent:   winRate,
		}
		if recentByCategory != nil {
			if snap, ok := recentByCategory[s.RatingCategoryID]; ok {
				sum := snap.SumDelta
				row.RecentRatingDelta = &sum
				t := snap.LastChangeAt.UTC()
				row.LastRatingChangeAt = &t
			}
		}
		ratings = append(ratings, row)
	}

	emailPub, phonePub := publicContacts(&u)

	return user.UserProfileResponse{
		ID:         u.ID,
		Type:       string(u.Type),
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		MiddleName: u.MiddleName,
		PhotoURL:   u.PhotoURL,
		BirthDate:  u.BirthDate,
		Email:      emailPub,
		Phone:      phonePub,
		Gender:     string(u.Gender),
		Country:    countryName,
		City:       u.City,
		Clubs:      clubs,
		Ratings:    ratings,
	}
}

func publicContacts(u *domain.User) (email *string, phone *string) {
	if u.Settings.ShowEmail && u.Email != nil {
		e := derefString(u.Email)
		if e != "" {
			email = &e
		}
	}
	if u.Settings.ShowPhoneNumber && u.Phone != "" {
		p := u.Phone
		phone = &p
	}
	return
}

func ToClubManager(u domain.User) club.ClubManagerDTO {
	return club.ClubManagerDTO{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		PhotoURL:  u.PhotoURL,
	}
}
