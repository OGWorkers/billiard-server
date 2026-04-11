package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
	"errors"
	"time"
)

type TournamentService struct {
	repo *repository.TournamentRepository
}

func NewTournamentService(r *repository.TournamentRepository) *TournamentService {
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

func (s *TournamentService) RegisterUser(req tournament.TournamentRegisterRequest) error {
	tour, err := s.repo.GetByID(req.TournamentID)
	if err != nil {
		return errors.New("tournament not found")
	}

	if tour.Status == domain.TournamentStatusFinished {
		return errors.New("tournament already finished")
	}

	for _, p := range tour.Players {
		if p.ID == req.UserID {
			return errors.New("user already registered")
		}
	}

	return s.repo.AddPlayer(req.TournamentID, req.UserID)
}
