package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/dto/user"
	"time"
)

func ToUserModel(req user.RegisterRequest, passwordHash string, birthDate *time.Time, createdAt time.Time) *domain.User {
	return &domain.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		MiddleName:   req.MiddleName,
		BirthDate:    birthDate,
		Role:         domain.RoleUser,
		Email:        req.Email,
		Phone:        req.Phone,
		Gender:       domain.Gender(req.Gender),
		City:         req.City,
		PasswordHash: passwordHash,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}
}

func ToUserProfile(u *domain.User) user.UserProfileResponse {

	clubs := make([]user.UserClubResponse, 0, len(u.Clubs))

	for _, club := range u.Clubs {
		clubs = append(clubs, ToUserClub(club))
	}

	return user.UserProfileResponse{
		ID:         u.ID,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		MiddleName: u.MiddleName,
		PhotoURL:   u.PhotoURL,
		BirthDate:  u.BirthDate.String(),
		Email:      u.Email,
		Phone:      u.Phone,
		Gender:     string(u.Gender),
		City:       u.City,
		Rating:     u.Rating,
		Clubs:      clubs,
	}
}

func ToUserTop(u *domain.User) user.UserTopResponse {
	return user.UserTopResponse{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		PhotoURL:  u.PhotoURL,
		City:      u.City,
		Rating:    u.Rating,
		// TODO: Реализовать функционал для реальных значений
		Wins:         0,
		MatchesCount: 0,
		WinsProcent:  0,
	}
}

func ToTournamentPlayer(u domain.User) tournament.TournamentPlayerDTO {
	return tournament.TournamentPlayerDTO{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		PhotoURL:  u.PhotoURL,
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
