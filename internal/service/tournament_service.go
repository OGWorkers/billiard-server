package service

import (
	"billiard-server/internal/domain"
)

type TournamentService struct {
	repo domain.TournamentRepository
}

func NewTournamentService(r domain.TournamentRepository) *TournamentService {
	return &TournamentService{repo: r}
}

func (s *TournamentService) CreateTournament(t *domain.Tournament) error {
	return s.repo.Create(t)
}

func (s *TournamentService) GetAll() ([]domain.Tournament, error) {
	return s.repo.GetAll()
}

func (s *TournamentService) GetByID(id int64) (*domain.Tournament, error) {
	return s.repo.GetByID(id)
}
