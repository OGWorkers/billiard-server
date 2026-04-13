package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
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
	t, err := s.getTournamentByID(id)
	if err != nil {
		return tournament.TournamentResponse{}, err
	}

	return mapper.ToTournamentResponse(t), nil
}

func (s *TournamentService) CreateTournament(t *tournament.CreateTournamentRequest) error {
	tModel := mapper.ToTournamentModel(t, time.Now())

	return s.repo.Create(tModel)
}

func (s *TournamentService) Update(
	tournamentID int64,
	userID int64,
	req tournament.UpdateTournamentRequest,
) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !s.isManager(tour, userID) {
		return httpx.ErrForbidden
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return errors.New("tournament cannot be updated")
	}

	updates := map[string]interface{}{}

	if req.Title != nil {
		updates["title"] = *req.Title
	}

	if req.Description != nil {
		updates["description"] = *req.Description
	}

	if req.StartDate != nil {
		updates["start_date"] = *req.StartDate
	}

	if req.ClubID != nil {
		updates["club_id"] = *req.ClubID
	}

	if len(updates) == 0 {
		return errors.New("nothing to update")
	}

	return s.repo.Update(tournamentID, updates)
}

func (s *TournamentService) Delete(tournamentID int64, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !s.isManager(tour, userID) {
		return httpx.ErrForbidden
	}

	return s.repo.Delete(tournamentID)
}

func (s *TournamentService) RegisterUser(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return errors.New("tournament registration is closed")
	}

	for _, p := range tour.Players {
		if p.ID == userID {
			return errors.New("already registered")
		}
	}

	return s.repo.AddPlayer(tournamentID, userID)
}

func (s *TournamentService) UnRegisterUser(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if tour.Status == domain.TournamentStatusFinished {
		return errors.New("tournament is finished")
	}

	for _, p := range tour.Players {
		if p.ID == userID {
			return errors.New("already not registered")
		}
	}

	return s.repo.RemovePlayer(tournamentID, userID)
}

func (s *TournamentService) StartTournament(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !s.isManager(tour, userID) {
		return httpx.ErrForbidden
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return errors.New("tournament cannot be started")
	}

	return s.repo.UpdateStatus(tournamentID, string(domain.TournamentStatusOngoing))
}

func (s *TournamentService) FinishTournament(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !s.isManager(tour, userID) {
		return httpx.ErrForbidden
	}

	if tour.Status != domain.TournamentStatusOngoing {
		return errors.New("tournament cannot be finished")
	}

	return s.repo.UpdateStatus(tournamentID, string(domain.TournamentStatusFinished))
}

func (s *TournamentService) getTournamentByID(tournamentID int64) (*domain.Tournament, error) {
	tour, err := s.repo.GetByID(tournamentID)
	if err != nil {
		return nil, errors.New("tournament not found")
	}
	return tour, nil
}

func (s *TournamentService) isManager(tour *domain.Tournament, userID int64) bool {
	for _, m := range tour.Club.Managers {
		if m.ID == userID {
			return true
		}
	}
	return false
}
