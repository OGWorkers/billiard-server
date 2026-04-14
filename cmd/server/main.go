package main

import (
	"billiard-server/config"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/database"
	"billiard-server/internal/domain"
	"billiard-server/internal/handler"
	"billiard-server/internal/repository"
	"billiard-server/internal/router"
	"billiard-server/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	cfg := config.Load()

	db := database.NewPostgres()

	db.AutoMigrate(
		&domain.User{},
		&domain.Club{},
		&domain.Tournament{},
		&domain.Match{},
		&domain.TournamentParticipant{},
		&domain.Bracket{},
		&domain.RatingCategory{},
		&domain.Rating{},
		&domain.PlayerStats{},
	)

	jwtManager := jwt.NewManager(cfg.JWTSecret)

	authHandler := handler.NewAuthHandler(jwtManager)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, jwtManager, &cfg)
	userHandler := handler.NewUserHandler(userService, &cfg)

	clubRepo := repository.NewClubRepository(db)
	clubService := service.NewClubService(clubRepo)
	clubHandler := handler.NewClubHandler(clubService)

	tournamentRepo := repository.NewTournamentRepository(db)
	tournamentService := service.NewTournamentService(tournamentRepo, clubRepo)
	tournamentHandler := handler.NewTournamentHandler(tournamentService)

	ratingRepo := repository.NewRatingRepository(db)
	ratingService := service.NewRatingService(ratingRepo)
	ratingHandler := handler.NewRatingHandler(ratingService)

	r := router.SetupRouter(authHandler, userHandler, tournamentHandler, clubHandler, ratingHandler, jwtManager)

	r.Run(":48082")
}
