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
	geo *geo.GeoHandler,
	tour *handler.TournamentHandler,
	tourApp *handler.TournamentApplicationHandler,
	club *handler.ClubHandler,
	rating *handler.PlayerStatsHandler,
	stats *handler.StatsHandler,
	match *handler.MatchHandler,
	jwt *jwt.Manager,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")

	RegisterAuthRoutes(api, auth, jwt)
	RegisterUserRoutes(api, user, jwt)
	RegisterClubRoutes(api, club, jwt)
	RegisterTournamentRoutes(api, tour, jwt)
	RegisterTournamentApplicationRoutes(api, tourApp, jwt)
	RegisterMatchRoutes(api, match, jwt)
	RegisterStatsRoutes(api, stats)
	RegisterRatingRoutes(api, rating)

	RegisterGeoRoutes(api, geo)

	return r
}
