package router

import (
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/geo"
	"billiard-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	auth *handler.AuthHandler,
	user *handler.UserHandler,
	notification *handler.NotificationHandler,
	geo *geo.GeoHandler,
	tour *handler.TournamentHandler,
	tourApp *handler.TournamentApplicationHandler,
	club *handler.ClubHandler,
	rating *handler.PlayerStatsHandler,
	stats *handler.StatsHandler,
	match *handler.MatchHandler,
	jwt *jwt.Manager,
	adminHandler *handler.AdminHandler,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")

	RegisterAuthRoutes(api, auth, jwt)
	RegisterUserRoutes(api, user, jwt)
	RegisterNotificationRoutes(api, notification, jwt)
	RegisterClubRoutes(api, club, jwt)
	RegisterTournamentRoutes(api, tour, jwt)
	RegisterTournamentApplicationRoutes(api, tourApp, jwt)
	RegisterMatchRoutes(api, match, jwt)
	RegisterStatsRoutes(api, stats)
	RegisterRatingRoutes(api, rating)

	RegisterAdminRoutes(api, adminHandler, jwt)

	RegisterGeoRoutes(api, geo)

	return r
}
