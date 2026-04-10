package main

import (
	"billiard-server/internal/database"
	"billiard-server/internal/domain"
	"billiard-server/internal/handler"
	"billiard-server/internal/repository"
	"billiard-server/internal/router"
	"billiard-server/internal/service"
)

func main() {
	db := database.NewPostgres()

	db.AutoMigrate(
		&domain.User{},
		&domain.Club{},
		&domain.Tournament{},
		&domain.Match{},
	)

	tournamentRepo := repository.NewTournamentRepository(db)
	tournamentService := service.NewTournamentService(tournamentRepo)
	tournamentHandler := handler.NewTournamentHandler(tournamentService)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	r := router.SetupRouter(tournamentHandler, userHandler)

	r.Run(":8080")
}
