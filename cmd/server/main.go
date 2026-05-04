package main

import (
	"billiard-server/config"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/database"
	"billiard-server/internal/domain"
	"billiard-server/internal/geo"
	"billiard-server/internal/geocoding"
	"billiard-server/internal/handler"
	"billiard-server/internal/repository"
	"billiard-server/internal/router"
	"billiard-server/internal/service"
	"billiard-server/internal/ws"
	"log"
	"path/filepath"

	"github.com/joho/godotenv"
)

func getCountriesPath() string {
	return filepath.Join("data", "countries.json")
}

func main() {
	godotenv.Load()

	cfg := config.Load()

	geoClient := geocoding.NewClient(cfg.GeocodingUserAgent)

	db := database.NewPostgres()

	db.AutoMigrate(
		&domain.User{},
		&domain.UserSettings{},
		&domain.Notification{},
		&domain.Club{},
		&domain.ClubBranch{},
		&domain.Tournament{},
		&domain.Match{},
		&domain.TournamentParticipant{},
		&domain.TournamentApplication{},
		&domain.UserApplicationUnreadState{},
		&domain.OrganizerTournamentApplicationSeen{},
		&domain.Bracket{},
		&domain.RatingCategory{},
		&domain.PlayerStats{},
		&domain.RatingChangeEvent{},
		&domain.Stats{},
		&domain.ApplicationJuridical{},
		&domain.Announcement{},
		&domain.AnnouncementImage{},
		&domain.ClubManagerInvitation{},
		&domain.Sponsor{},
		&domain.Advertisement{},
	)

	if err := database.MigrateAnnouncementSchema(db); err != nil {
		log.Fatal(err)
	}

	if err := database.SeedDefaults(db); err != nil {
		log.Fatal(err)
	}

	jwtManager := jwt.NewManager(cfg.JWTSecret)

	wsHub := ws.NewHub()
	wsHandler := handler.NewWSHandler(wsHub, jwtManager)

	geoRepo, err := geo.NewGeoRepo(getCountriesPath())
	if err != nil {
		log.Fatal(err)
	}

	geoService := geo.NewGeoService(geoRepo)
	geoHandler := geo.NewGeoHandler(geoService)

	userRepo := repository.NewUserRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	juridicalAppRepo := repository.NewApplicationRepository(db)
	clubRepo := repository.NewClubRepository(db)
	branchRepo := repository.NewClubBranchRepository(db)
	ratingRepo := repository.NewPlayerStatsRepository(db)
	ratingService := service.NewPlayerStatsService(ratingRepo)
	userService := service.NewUserService(userRepo, juridicalAppRepo, clubRepo, geoService, ratingRepo)
	notificationService := service.NewNotificationService(notificationRepo)

	authService := service.NewAuthService(userRepo, userService, geoService, jwtManager, &cfg)

	authHandler := handler.NewAuthHandler(authService, jwtManager, &cfg)

	notificationHandler := handler.NewNotificationHandler(notificationService)

	clubService := service.NewClubService(clubRepo, branchRepo, geoClient, geoService)
	clubHandler := handler.NewClubHandler(clubService)
	geocodeHandler := handler.NewGeocodeHandler(geoClient)

	clubInvRepo := repository.NewClubManagerInvitationRepository(db)
	clubManagerInvitationService := service.NewClubManagerInvitationService(
		clubInvRepo,
		clubRepo,
		userRepo,
		notificationRepo,
	)
	clubManagerInvitationHandler := handler.NewClubManagerInvitationHandler(clubManagerInvitationService)

	tournamentRepo := repository.NewTournamentRepository(db)
	matchRepo := repository.NewMatchRepository(db)

	bracketBuilder := service.NewBracketBuilder()
	bracketRules := service.NewBracketRulesService(matchRepo)
	bracketRepo := repository.NewBracketRepository(db)
	matchService := service.NewMatchService(matchRepo, bracketRepo, tournamentRepo, bracketRules, wsHub)
	matchHandler := handler.NewMatchHandler(matchService)

	tournamentService := service.NewTournamentService(
		tournamentRepo,
		bracketBuilder,
		bracketRules,
		bracketRepo,
		clubRepo,
		branchRepo,
		matchRepo,
		ratingService,
		wsHub,
		db,
	)
	tournamentHandler := handler.NewTournamentHandler(tournamentService)

	appRepo := repository.NewTournamentApplicationRepository(db)
	unreadRepo := repository.NewApplicationUnreadRepository(db)
	applicationUnreadService := service.NewApplicationUnreadService(
		unreadRepo,
		appRepo,
		tournamentRepo,
		clubInvRepo,
	)
	userHandler := handler.NewUserHandler(userService, applicationUnreadService)

	appService := service.NewTournamentApplicationService(
		appRepo,
		tournamentRepo,
		bracketBuilder,
		bracketRules,
		bracketRepo,
		matchRepo,
		wsHub,
	)
	appHandler := handler.NewTournamentApplicationHandler(appService)

	ratingHandler := handler.NewPlayerStatsHandler(ratingService)

	statsRepo := repository.NewStatsRepository(db)
	statsService := service.NewStatsService(statsRepo, userRepo, clubRepo, tournamentRepo)
	statsHandler := handler.NewStatsHandler(statsService)

	announcementRepo := repository.NewAnnouncementRepository(db)
	announcementService := service.NewAnnouncementService(announcementRepo)
	announcementHandler := handler.NewAnnouncementHandler(announcementService)

	uploadService := service.NewUploadService(cfg.UploadsDir, cfg.UploadsURLPrefix, cfg.MaxUploadSize)
	uploadHandler := handler.NewUploadHandler(uploadService)

	sponsorRepo := repository.NewSponsorRepository(db)
	sponsorService := service.NewSponsorService(sponsorRepo)
	sponsorHandler := handler.NewSponsorHandler(sponsorService)

	advertisementRepo := repository.NewAdvertisementRepository(db)
	advertisementService := service.NewAdvertisementService(advertisementRepo)
	advertisementHandler := handler.NewAdvertisementHandler(advertisementService)

	adminService := service.NewAdminService(userRepo, juridicalAppRepo, notificationRepo, clubRepo, tournamentRepo, announcementRepo, authService)
	adminHandler := handler.NewAdminHandler(adminService)

	if err := statsService.Refresh(); err != nil {
		log.Fatal(err)
	}

	r := router.SetupRouter(authHandler, userHandler, notificationHandler, geoHandler, tournamentHandler, appHandler,
		clubHandler, geocodeHandler, clubManagerInvitationHandler, ratingHandler, statsHandler, matchHandler, announcementHandler, uploadHandler, sponsorHandler, advertisementHandler, jwtManager,
		adminHandler, wsHandler, cfg.UploadsDir, cfg.UploadsURLPrefix, cfg.MaxUploadSize)

	r.Run(":8080")
}
