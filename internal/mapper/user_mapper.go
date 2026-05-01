package mapper

import (
	"billiard-server/internal/domain"
	auth_dto "billiard-server/internal/dto/auth"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/dto/user_settings"
	"time"
)

func ToUserModel(req auth_dto.RegisterRequest, passwordHash string, createdAt time.Time, userType domain.UserType) *domain.User {
	return &domain.User{
        Type:         userType,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		MiddleName:   req.MiddleName,
		BirthDate:    req.BirthDate,
		Role:         domain.RoleUser,
		Email:        req.Email,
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

func ToUserProfile(u domain.User, countryName string) user.UserProfileResponse {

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

		ratings = append(ratings, user.UserRatingResponse{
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
		})
	}

	return user.UserProfileResponse{
		ID:         u.ID,
		Type:       string(u.Type),
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		MiddleName: u.MiddleName,
		PhotoURL:   u.PhotoURL,
		BirthDate:  u.BirthDate,
		Email:      u.Email,
		Phone:      u.Phone,
		Gender:     string(u.Gender),
		Country:    countryName,
		City:       u.City,
		Clubs:      clubs,
		Ratings:    ratings,
	}
}

func ApplyUserPrivacy(resp *user.UserProfileResponse, settings *domain.UserSettings) {
	if settings == nil {
		return
	}

	if !settings.ShowEmail {
		resp.Email = ""
	}

	if !settings.ShowPhoneNumber {
		resp.Phone = ""
	}
}

func ToClubManager(u domain.User) club.ClubManagerDTO {
	return club.ClubManagerDTO{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		PhotoURL:  u.PhotoURL,
	}
}

func ToUserSettingsResponse(u domain.UserSettings) user_settings.UserSettingsRespose {
	return user_settings.UserSettingsRespose{
		ShowEmail:       u.ShowEmail,
		ShowPhoneNumber: u.ShowPhoneNumber,
	}
}
