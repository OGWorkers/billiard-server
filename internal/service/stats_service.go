package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/stats"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
)

type StatsService struct {
	repo           *repository.StatsRepository
	userRepo       *repository.UserRepository
	clubRepo       *repository.ClubRepository
	tournamentRepo *repository.TournamentRepository
}

func NewStatsService(
	r *repository.StatsRepository,
	u *repository.UserRepository,
	c *repository.ClubRepository,
	t *repository.TournamentRepository,
) *StatsService {
	return &StatsService{repo: r, userRepo: u, clubRepo: c, tournamentRepo: t}
}

func (s *StatsService) Get() (stats.StatsResponse, error) {
	st, err := s.repo.Get()
	if err != nil {
		return stats.StatsResponse{}, err
	}

	return mapper.ToStatsResponse(st), nil
}

func (s *StatsService) Refresh() error {
	users, _ := s.userRepo.Count()
	clubs, _ := s.clubRepo.Count()
	tournaments, _ := s.tournamentRepo.Count()

	return s.repo.Upsert(&domain.Stats{
		ID:          1,
		Users:       users,
		Clubs:       clubs,
		Tournaments: tournaments,
	})
}
