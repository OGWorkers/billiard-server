package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/stats"
)

func ToStatsResponse(s *domain.Stats) stats.StatsResponse {
	return stats.StatsResponse{
		Users:       s.Users,
		Clubs:       s.Clubs,
		Tournaments: s.Tournaments,
	}
}
