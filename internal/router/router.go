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
	geocode *handler.GeocodeHandler,
	clubInv *handler.ClubManagerInvitationHandler,
	rating *handler.PlayerStatsHandler,
	stats *handler.StatsHandler,
	match *handler.MatchHandler,
	announcement *handler.AnnouncementHandler,
	upload *handler.UploadHandler,
	sponsor *handler.SponsorHandler,
	advertisement *handler.AdvertisementHandler,
	jwt *jwt.Manager,
	adminHandler *handler.AdminHandler,
	wsHandler *handler.WSHandler,
	uploadsDir string,
	uploadsURLPrefix string,
	maxUploadSize int64,
) *gin.Engine {
	r := gin.Default()

	r.MaxMultipartMemory = maxUploadSize

	r.Static(uploadsURLPrefix, uploadsDir)

	RegisterWSRoutes(r, wsHandler)

	api := r.Group("/api")

	RegisterAuthRoutes(api, auth, jwt)
	RegisterUserRoutes(api, user, clubInv, jwt)
	RegisterNotificationRoutes(api, notification, jwt)
	RegisterClubRoutes(api, club, clubInv, jwt)
	RegisterGeocodeRoutes(api, geocode, jwt)
	RegisterClubManagerInvitationRoutes(api, clubInv, jwt)
	RegisterTournamentRoutes(api, tour, jwt)
	RegisterTournamentApplicationRoutes(api, tourApp, jwt)
	RegisterMatchRoutes(api, match, jwt)
	RegisterStatsRoutes(api, stats)
	RegisterRatingRoutes(api, rating)
	RegisterAnnouncementRoutes(api, announcement, jwt)
	RegisterUploadRoutes(api, upload, jwt)
	RegisterSponsorRoutes(api, sponsor)
	RegisterAdvertisementRoutes(api, advertisement)

	RegisterAdminRoutes(api, adminHandler, sponsor, advertisement, jwt)

	RegisterGeoRoutes(api, geo)

	return r
}
