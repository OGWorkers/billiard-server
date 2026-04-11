package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/mapper"
	"time"
)

type TournamentService struct {
	repo domain.TournamentRepository
}

func NewTournamentService(r domain.TournamentRepository) *TournamentService {
	return &TournamentService{repo: r}
}

func (s *TournamentService) CreateTournament(t *tournament.CreateTournamentRequest) error {
	tModel := mapper.ToTournamentModel(t, time.Now())

	return s.repo.Create(tModel)
}

func (s *TournamentService) GetAll(clubID *int64) ([]tournament.TournamentListResponse, error) {

	tours, err := s.repo.GetAll(clubID)
	if err != nil {
		return nil, err
	}

	result := make([]tournament.TournamentListResponse, 0, len(tours))

	for i := range tours {
		result = append(result, mapper.ToTournamentList(&tours[i]))
	}

	return result, nil
}

func (s *TournamentService) GetByID(id int64) (tournament.TournamentResponse, error) {
	t, err := s.repo.GetByID(id)
	if err != nil {
		return tournament.TournamentResponse{}, err
	}

	return mapper.ToTournamentResponse(t), nil
}
