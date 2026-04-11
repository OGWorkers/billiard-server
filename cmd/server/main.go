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
	)

	jwtManager := jwt.NewManager(cfg.JWTSecret)

	tournamentRepo := repository.NewTournamentRepository(db)
	tournamentService := service.NewTournamentService(tournamentRepo)
	tournamentHandler := handler.NewTournamentHandler(tournamentService)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, jwtManager, &cfg)
	userHandler := handler.NewUserHandler(userService)

	clubRepo := repository.NewClubRepository(db)
	clubService := service.NewClubService(clubRepo)
	clubHandler := handler.NewClubHandler(clubService)

	r := router.SetupRouter(tournamentHandler, userHandler, clubHandler, jwtManager)

	r.Run(":48082")
}
