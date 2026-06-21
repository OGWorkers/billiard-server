package main

import (
	"billiard-server/config"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/database"
	"billiard-server/internal/geo"
	"billiard-server/internal/geocoding"
	"billiard-server/internal/handler"
	"billiard-server/internal/repository"
	"billiard-server/internal/router"
	"billiard-server/internal/service"
	"billiard-server/internal/ws"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
)

func getCountriesPath() string {
	return filepath.Join("data", "countries.json")
}

func main() {
	_ = godotenv.Load()
	log.Println("starting billiard-server")

	cfg := config.Load()
	log.Println("configuration loaded")

	geoClient := geocoding.NewClient(cfg.GeocodingUserAgent)

	db := database.NewPostgres(cfg.DatabaseDSN, database.PoolConfig{
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxLifetime: cfg.DBConnMaxLifetime,
		ConnMaxIdleTime: cfg.DBConnMaxIdleTime,
	})
	log.Println("database connection established")

	if err := database.AutoMigrateModels(db); err != nil {
		log.Fatal("schema migration failed:", err)
	}
	if err := database.RunDataMigrations(db); err != nil {
		log.Fatal("data migration failed:", err)
	}
	log.Println("database migrations applied")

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
	subscriptionRepo := repository.NewSubscriptionRepository(db)
	ratingService := service.NewPlayerStatsService(ratingRepo)
	userService := service.NewUserService(userRepo, juridicalAppRepo, clubRepo, geoService, ratingRepo, subscriptionRepo)
	notificationService := service.NewNotificationService(notificationRepo)

	authService := service.NewAuthService(userRepo, userService, geoService, jwtManager, &cfg)

	authHandler := handler.NewAuthHandler(authService, jwtManager, &cfg)

	notificationHandler := handler.NewNotificationHandler(notificationService)

	clubService := service.NewClubService(clubRepo, branchRepo, geoClient, geoService)
	clubHandler := handler.NewClubHandler(clubService)
	clubAppRepo := repository.NewClubApplicationRepository(db)
	clubApplicationService := service.NewClubApplicationService(
		clubAppRepo,
		clubService,
		subscriptionRepo,
		notificationRepo,
		userRepo,
	)
	clubApplicationHandler := handler.NewClubApplicationHandler(clubApplicationService)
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
		subscriptionRepo,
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
		notificationRepo,
	)
	userHandler := handler.NewUserHandler(userService, applicationUnreadService)

	appService := service.NewTournamentApplicationService(
		appRepo,
		tournamentRepo,
		notificationRepo,
		bracketBuilder,
		bracketRules,
		bracketRepo,
		matchRepo,
		wsHub,
	)
	appHandler := handler.NewTournamentApplicationHandler(appService)

	ratingHandler := handler.NewPlayerStatsHandler(ratingService)

	statsService := service.NewStatsService(userRepo, clubRepo, tournamentRepo)
	statsHandler := handler.NewStatsHandler(statsService)

	announcementRepo := repository.NewAnnouncementRepository(db)
	announcementService := service.NewAnnouncementService(announcementRepo, subscriptionRepo)
	announcementHandler := handler.NewAnnouncementHandler(announcementService)

	uploadService := service.NewUploadService(cfg.UploadsDir, cfg.UploadsURLPrefix, cfg.MaxUploadSize)
	uploadHandler := handler.NewUploadHandler(uploadService)

	sponsorRepo := repository.NewSponsorRepository(db)
	sponsorService := service.NewSponsorService(sponsorRepo)
	sponsorHandler := handler.NewSponsorHandler(sponsorService)

	advertisementRepo := repository.NewAdvertisementRepository(db)
	advertisementService := service.NewAdvertisementService(advertisementRepo)
	advertisementHandler := handler.NewAdvertisementHandler(advertisementService)

	siteContactRepo := repository.NewSiteContactRepository(db)
	siteContactService := service.NewSiteContactService(siteContactRepo)
	siteContactHandler := handler.NewSiteContactHandler(siteContactService)

	subscriptionPaymentRepo := repository.NewSubscriptionPaymentRepository(db)
	subscriptionPaymentService := service.NewSubscriptionPaymentService(subscriptionPaymentRepo)
	subscriptionPaymentHandler := handler.NewSubscriptionPaymentHandler(subscriptionPaymentService)

	subscriptionExpiryService := service.NewSubscriptionExpiryService(subscriptionRepo, time.Hour)
	subscriptionExpiryService.Start()

	adminService := service.NewAdminService(userRepo, juridicalAppRepo, notificationRepo, clubRepo, tournamentRepo, announcementRepo, subscriptionRepo, subscriptionPaymentRepo, authService)
	adminHandler := handler.NewAdminHandler(adminService, &cfg)

	r := router.SetupRouter(authHandler, userHandler, notificationHandler, geoHandler, tournamentHandler, appHandler,
		clubHandler, clubApplicationHandler, geocodeHandler, clubManagerInvitationHandler, ratingHandler, statsHandler, matchHandler, announcementHandler, uploadHandler, sponsorHandler, advertisementHandler, siteContactHandler, subscriptionPaymentHandler, jwtManager,
		adminHandler, wsHandler, cfg.UploadsDir, cfg.UploadsURLPrefix, cfg.MaxUploadSize)

	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("server is listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
