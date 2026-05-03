package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"billiard-server/internal/ws"
)

type TournamentApplicationService struct {
	appRepo        *repository.TournamentApplicationRepository
	tournamentRepo *repository.TournamentRepository
	bracketBuilder *BracketBuilder
	bracketRules   *BracketRulesService
	bracketRepo    *repository.BracketRepository
	matchRepo      *repository.MatchRepository
	hub            *ws.Hub
}

func NewTournamentApplicationService(
	appRepo *repository.TournamentApplicationRepository,
	tournamentRepo *repository.TournamentRepository,
	bracketBuilder *BracketBuilder,
	bracketRules *BracketRulesService,
	bracketRepo *repository.BracketRepository,
	matchRepo *repository.MatchRepository,
	hub *ws.Hub,
) *TournamentApplicationService {
	return &TournamentApplicationService{
		appRepo:        appRepo,
		tournamentRepo: tournamentRepo,
		bracketBuilder: bracketBuilder,
		bracketRules:   bracketRules,
		bracketRepo:    bracketRepo,
		matchRepo:      matchRepo,
		hub:            hub,
	}
}

func (s *TournamentApplicationService) Create(userID int64, req *tournament.CreateApplicationRequest) (*tournament.ApplicationResponse, error) {
	tour, err := s.tournamentRepo.GetByID(req.TournamentID)
	if err != nil {
		return nil, httpx.ErrNotFound("tournament")
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return nil, httpx.ErrBadRequest("tournament registration is closed")
	}

	count, err := s.appRepo.CountByTournamentAndUser(req.TournamentID, userID)
	if err != nil {
		return nil, err
	}

	if count > 0 {
		return nil, httpx.ErrBadRequest("application already submitted")
	}

	app := mapper.ToApplicationModel(req, userID)

	if err := s.appRepo.Create(app); err != nil {
		return nil, err
	}

	res := mapper.ToApplicationResponse(app)
	return &res, nil
}

func (s *TournamentApplicationService) GetByTournament(tournamentID, userID int64) ([]tournament.ApplicationResponse, error) {
	tour, err := s.tournamentRepo.GetByID(tournamentID)
	if err != nil {
		return nil, httpx.ErrNotFound("tournament")
	}

	if !isTourClubManager(tour, userID) {
		return nil, httpx.ErrForbidden()
	}

	apps, err := s.appRepo.GetByTournamentID(tournamentID)
	if err != nil {
		return nil, err
	}

	result := make([]tournament.ApplicationResponse, 0, len(apps))
	for i := range apps {
		result = append(result, mapper.ToApplicationResponse(&apps[i]))
	}

	return result, nil
}

func (s *TournamentApplicationService) GetMy(userID int64) ([]tournament.ApplicationResponse, error) {
	apps, err := s.appRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	result := make([]tournament.ApplicationResponse, 0, len(apps))
	for i := range apps {
		result = append(result, mapper.ToApplicationResponse(&apps[i]))
	}

	return result, nil
}

func (s *TournamentApplicationService) UpdateStatus(applicationID, userID int64, req *tournament.UpdateApplicationStatusRequest) error {
	status := domain.ApplicationStatus(req.Status)
	if !domain.IsValidApplicationStatus(status) {
		return httpx.ErrBadRequest("status must be one of: approved, rejected")
	}

	app, err := s.appRepo.GetByID(applicationID)
	if err != nil {
		return httpx.ErrNotFound("application")
	}

	if app.Status != domain.ApplicationStatusPending {
		return httpx.ErrBadRequest("application already processed")
	}

	tour, err := s.tournamentRepo.GetByID(app.TournamentID)
	if err != nil {
		return httpx.ErrNotFound("tournament")
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
	}

	if err := s.appRepo.UpdateStatus(applicationID, string(status)); err != nil {
		return err
	}

	if status == domain.ApplicationStatusApproved {
		if err := s.addApprovedPlayer(app.TournamentID, app.UserID); err != nil {
			return err
		}
		s.publishTournamentParticipantsUpdated(app.TournamentID)
		s.publishTournamentBracketUpdated(app.TournamentID)
	}

	return nil
}

func (s *TournamentApplicationService) publishTournamentParticipantsUpdated(tournamentID int64) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(ws.TournamentRoom(tournamentID), ws.EventTournamentParticipantsUpdated, map[string]any{
		"tournamentId": tournamentID,
	})
}

func (s *TournamentApplicationService) publishTournamentBracketUpdated(tournamentID int64) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(ws.TournamentRoom(tournamentID), ws.EventTournamentBracketUpdated, map[string]any{
		"tournamentId": tournamentID,
	})
}

func (s *TournamentApplicationService) addApprovedPlayer(tournamentID, userID int64) error {
	var count int64
	if err := s.tournamentRepo.CountParticipant(tournamentID, userID, &count); err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	if err := s.tournamentRepo.AddPlayer(tournamentID, userID); err != nil {
		return err
	}

	bracket, err := s.tournamentRepo.GetBracketByTournamentID(tournamentID)
	if err != nil {
		return err
	}

	if bracket.IsLocked {
		return nil
	}

	participants, err := s.tournamentRepo.GetParticipants(tournamentID)
	if err != nil {
		return err
	}

	matches := s.bracketBuilder.Build(participants, *bracket)

	if err := s.matchRepo.ReplaceByBracketID(bracket.ID, matches); err != nil {
		return err
	}
	if err := s.bracketRules.ApplyGraphLinks(*bracket, matches); err != nil {
		return err
	}
	return s.bracketRules.AutoAdvanceVirtualByes(bracket.ID)
}
