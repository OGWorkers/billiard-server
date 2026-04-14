package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/dto/user"
	"time"
)

func ToUserModel(req user.RegisterRequest, passwordHash string, createdAt time.Time) *domain.User {
	return &domain.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		MiddleName:   req.MiddleName,
		BirthDate:    req.BirthDate,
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

	ratingMap := make(map[int64]domain.Rating)
	for _, r := range u.Ratings {
		ratingMap[r.RatingCategoryID] = r
	}

	statsMap := make(map[int64]domain.PlayerStats)
	for _, s := range u.Stats {
		statsMap[s.RatingCategoryID] = s
	}

	ratings := make([]user.UserRatingResponse, 0, len(ratingMap))

	for categoryID, rating := range ratingMap {

		stats := statsMap[categoryID]

		var winRate int64
		if stats.MatchesPlayed > 0 {
			winRate = stats.Wins * 100 / stats.MatchesPlayed
		}

		ratings = append(ratings, user.UserRatingResponse{
			Category: rating.RatingCategory.Name,
			Rating:   int(rating.Value),

			FirstPlaces:  stats.FirstPlaces,
			SecondPlaces: stats.SecondPlaces,
			ThirdPlaces:  stats.ThirdPlaces,

			MatchesPlayed: stats.MatchesPlayed,
			Wins:          stats.Wins,
			Losses:        stats.Losses,
			WinsProcent:   winRate,
		})
	}

	return user.UserProfileResponse{
		ID:         u.ID,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		MiddleName: u.MiddleName,
		PhotoURL:   u.PhotoURL,
		BirthDate:  u.BirthDate,
		Email:      u.Email,
		Phone:      u.Phone,
		Gender:     string(u.Gender),
		City:       u.City,
		Clubs:      clubs,
		Ratings:    ratings,
	}
}

func ToTournamentPlayer(u domain.User) tournament.TournamentParticipantDTO {
	return tournament.TournamentParticipantDTO{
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
