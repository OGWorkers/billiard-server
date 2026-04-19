package main

import (
	"billiard-server/config"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/database"
	"billiard-server/internal/domain"
	"billiard-server/internal/geo"
	"billiard-server/internal/handler"
	"billiard-server/internal/repository"
	"billiard-server/internal/router"
	"billiard-server/internal/service"
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func getCountriesPath() string {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}

	root := filepath.Join(filepath.Dir(exe), "..")

	return filepath.Join(root, "data", "countries.json")
}

func main() {
	godotenv.Load()

	cfg := config.Load()

	db := database.NewPostgres()

	db.AutoMigrate(
		&domain.User{},
		&domain.UserSettings{},
		&domain.Club{},
		&domain.Tournament{},
		&domain.Match{},
		&domain.TournamentParticipant{},
		&domain.Bracket{},
		&domain.RatingCategory{},
		&domain.PlayerStats{},
		&domain.Stats{},
	)

	if err := database.SeedDefaults(db); err != nil {
		log.Fatal(err)
	}

	jwtManager := jwt.NewManager(cfg.JWTSecret)

	geoRepo, err := geo.NewGeoRepo(getCountriesPath())
	if err != nil {
		log.Fatal(err)
	}

	geoService := geo.NewGeoService(geoRepo)
	geoHandler := geo.NewGeoHandler(geoService)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, geoService)

	authService := service.NewAuthService(userRepo, userService, geoService, jwtManager, &cfg)

	authHandler := handler.NewAuthHandler(authService, jwtManager, &cfg)

	userHandler := handler.NewUserHandler(userService, &cfg)

	clubRepo := repository.NewClubRepository(db)
	clubService := service.NewClubService(clubRepo)
	clubHandler := handler.NewClubHandler(clubService)

	tournamentRepo := repository.NewTournamentRepository(db)
	matchRepo := repository.NewMatchRepository(db)

	bracketBuilder := service.NewBracketBuilder()
	bracketRepo := repository.NewBracketRepository(db)
	matchService := service.NewMatchService(matchRepo, bracketRepo, tournamentRepo)
	matchHandler := handler.NewMatchHandler(matchService)

	tournamentService := service.NewTournamentService(tournamentRepo, bracketBuilder, bracketRepo, clubRepo, matchRepo)
	tournamentHandler := handler.NewTournamentHandler(tournamentService)

	ratingRepo := repository.NewPlayerStatsRepository(db)
	ratingService := service.NewPlayerStatsService(ratingRepo)
	ratingHandler := handler.NewPlayerStatsHandler(ratingService)

	statsRepo := repository.NewStatsRepository(db)
	statsService := service.NewStatsService(statsRepo, userRepo, clubRepo, tournamentRepo)
	statsHandler := handler.NewStatsHandler(statsService)

	if err := statsService.Refresh(); err != nil {
		log.Fatal(err)
	}

	r := router.SetupRouter(authHandler, userHandler, geoHandler, tournamentHandler,
		clubHandler, ratingHandler, statsHandler, matchHandler,
		jwtManager)

	r.Run(":48082")
}
