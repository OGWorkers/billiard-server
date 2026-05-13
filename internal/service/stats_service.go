package service

import (
	"billiard-server/internal/dto/stats"
	"billiard-server/internal/repository"
)

type StatsService struct {
	userRepo       *repository.UserRepository
	clubRepo       *repository.ClubRepository
	tournamentRepo *repository.TournamentRepository
}

func NewStatsService(
	u *repository.UserRepository,
	c *repository.ClubRepository,
	t *repository.TournamentRepository,
) *StatsService {
	return &StatsService{userRepo: u, clubRepo: c, tournamentRepo: t}
}

func (s *StatsService) Get() (stats.StatsResponse, error) {
	users, err := s.userRepo.Count()
	if err != nil {
		return stats.StatsResponse{}, err
	}

	clubs, err := s.clubRepo.Count()
	if err != nil {
		return stats.StatsResponse{}, err
	}

	tournaments, err := s.tournamentRepo.Count()
	if err != nil {
		return stats.StatsResponse{}, err
	}

	return stats.StatsResponse{
		Users:       users,
		Clubs:       clubs,
		Tournaments: tournaments,
	}, nil
}
