package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"errors"
	"time"

	"gorm.io/gorm"
)

type TournamentService struct {
	repo           *repository.TournamentRepository
	bracketBuilder *BracketBuilder
	bracketRepo    *repository.BracketRepository
	clubRepo       *repository.ClubRepository
	matchRepo      *repository.MatchRepository
}

func NewTournamentService(
	r *repository.TournamentRepository,
	bracketBuilder *BracketBuilder,
	bracketRepo *repository.BracketRepository,
	clubRepo *repository.ClubRepository,
	matchRepo *repository.MatchRepository,
) *TournamentService {
	return &TournamentService{
		repo:           r,
		bracketBuilder: bracketBuilder,
		bracketRepo:    bracketRepo,
		clubRepo:       clubRepo,
		matchRepo:      matchRepo,
	}
}

func (s *TournamentService) CreateTournament(
	req *tournament.CreateTournamentRequest,
	userID int64,
) (*tournament.TournamentResponse, error) {

	club, err := s.clubRepo.GetByID(req.ClubID)
	if err != nil {
		return nil, httpx.ErrNotFound("club")
	}

	if !isClubManager(club, userID) {
		return nil, httpx.ErrForbidden()
	}

	model := mapper.ToTournamentModel(req, time.Now())

	created, err := s.repo.Create(model)
	if err != nil {
		return nil, err
	}

	bracket := &domain.Bracket{
		TournamentID: created.ID,
		Type:         domain.BracketSingleElimination,
		IsLocked:     false,
	}

	if req.Bracket != nil {
		b := req.Bracket
		if b.MatchesRule != nil {
			bracket.MatchesRule = domain.MatchesRule(*b.MatchesRule)
		}
		if b.TargetValue != nil {
			bracket.TargetValue = *b.TargetValue
		}
		if b.HasThirdPlace != nil {
			bracket.HasThirdPlace = *b.HasThirdPlace
		}
		if b.Type != nil {
			bracket.Type = domain.BracketType(*b.Type)
		}
	}

	_, err = s.bracketRepo.CreateBracket(bracket)
	if err != nil {
		return nil, err
	}

	res := mapper.ToTournamentResponse(created)
	return &res, nil
}

func (s *TournamentService) GetAll(
	clubID, participantId *int64,
	status *domain.TournamentStatus,
) ([]tournament.TournamentListResponse, error) {

	tours, err := s.repo.GetAll(clubID, participantId, status)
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

func (s *TournamentService) Update(
	id int64,
	userID int64,
	req tournament.UpdateTournamentRequest,
) (*tournament.TournamentResponse, error) {
	tour, err := s.getTournamentByID(id)
	if err != nil {
		return nil, err
	}

	if !isTourClubManager(tour, userID) {
		return nil, httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return nil, errors.New("tournament cannot be updated")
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

	updates["updated_at"] = gorm.Expr("NOW()")

	var bracketUpdates = map[string]interface{}{}

	if req.Bracket != nil {
		bracket := req.Bracket

		if bracket.MatchesRule != nil {
			bracketUpdates["matches_rule"] = *bracket.MatchesRule
		}
		if bracket.TargetValue != nil {
			bracketUpdates["target_value"] = *bracket.TargetValue
		}
		if bracket.HasThirdPlace != nil {
			bracketUpdates["has_third_place"] = *bracket.HasThirdPlace
		}
		if bracket.Type != nil {
			bracketUpdates["type"] = *bracket.Type
		}

		bracketUpdates["updated_at"] = gorm.Expr("NOW()")
	}

	if (len(updates) + len(bracketUpdates)) == 0 {
		return nil, errors.New("nothing to update")
	}

	if len(updates) != 0 {
		if err := s.repo.Update(id, updates); err != nil {
			return nil, err
		}
	}

	updatedTour, err := s.getTournamentByID(id)
	if err != nil {
		return nil, err
	}

	var bracketID = updatedTour.Bracket.ID

	if len(bracketUpdates) != 0 {
		if err := s.bracketRepo.Update(bracketID, bracketUpdates); err != nil {
			return nil, err
		}
		if err := s.RebuildBracket(id); err != nil {
			return nil, err
		}
	}

	tResponse := mapper.ToTournamentResponse(updatedTour)

	return &tResponse, nil
}

func (s *TournamentService) Delete(tournamentID int64, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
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

	var count int64
	err = s.repo.CountParticipant(tournamentID, userID, &count)
	if err != nil {
		return err
	}

	if count > 0 {
		return errors.New("already registered")
	}

	if err := s.repo.AddPlayer(tournamentID, userID); err != nil {
		return err
	}

	if err := s.RebuildBracket(tournamentID); err != nil {
		return err
	}

	return nil
}

func (s *TournamentService) UnRegisterUser(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if tour.Status == domain.TournamentStatusFinished {
		return errors.New("tournament is finished")
	}

	var count int64
	err = s.repo.CountParticipant(tournamentID, userID, &count)
	if err != nil {
		return err
	}

	if count == 0 {
		return errors.New("user is not registered")
	}

	if err := s.repo.RemovePlayer(tournamentID, userID); err != nil {
		return err
	}

	if tour.Status == domain.TournamentStatusUpcoming {
		if err := s.RebuildBracket(tournamentID); err != nil {
			return err
		}
	}

	return nil
}

func (s *TournamentService) StartTournament(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return errors.New("tournament cannot be started")
	}

	bracket, err := s.repo.GetBracketByTournamentID(tournamentID)
	if err != nil {
		return err
	}

	if err := s.repo.LockBracket(bracket.ID); err != nil {
		return err
	}

	return s.repo.UpdateStatus(tournamentID, string(domain.TournamentStatusOngoing))
}

func (s *TournamentService) FinishTournament(tournamentID, userID int64) error {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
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

func (s *TournamentService) GetBracket(tournamentID int64) (tournament.BracketResponse, error) {
	tour, err := s.getTournamentByID(tournamentID)
	if err != nil {
		return tournament.BracketResponse{}, err
	}

	bracket := tour.Bracket

	matches, err := s.repo.GetMatchesByBracketId(bracket.ID)
	if err != nil {
		return tournament.BracketResponse{}, err
	}

	return mapper.ToBracketResponse(bracket, matches), nil
}

func (s *TournamentService) RebuildBracket(tournamentID int64) error {
	bracket, err := s.repo.GetBracketByTournamentID(tournamentID)
	if err != nil {
		return err
	}

	if bracket.IsLocked {
		return errors.New("bracket is locked")
	}

	participants, err := s.repo.GetParticipants(tournamentID)
	if err != nil {
		return err
	}

	matches := s.bracketBuilder.Build(participants, *bracket)

	if err := s.matchRepo.DeleteByBracketID(bracket.ID); err != nil {
		return err
	}

	if len(matches) == 0 {
		return nil
	}

	if bracket.Type == domain.BracketDoubleElimination {
		if err := s.matchRepo.ReplaceDoubleEliminationMatches(bracket.ID, matches); err != nil {
			return err
		}
	} else {
		if err := s.matchRepo.ReplaceByBracketID(bracket.ID, matches); err != nil {
			return err
		}
	}

	return nil
}

func isTourClubManager(tour *domain.Tournament, userID int64) bool {
	return isClubManager(&tour.Club, userID)
}
