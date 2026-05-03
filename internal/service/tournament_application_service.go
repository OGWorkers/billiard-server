package service

import (
	"errors"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"billiard-server/internal/ws"

	"gorm.io/gorm"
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

	app := mapper.ToApplicationModel(req, userID)

	if err := s.appRepo.CreateOrResubmit(app); err != nil {
		if errors.Is(err, repository.ErrTournamentApplicationDuplicateActive) {
			return nil, httpx.ErrBadRequest("application already submitted")
		}
		if errors.Is(err, repository.ErrTournamentApplicationRejectedBlocked) {
			return nil, httpx.ErrBadRequest("application was rejected for this tournament")
		}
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

func (s *TournamentApplicationService) CancelMyApplication(applicationID, userID int64) error {
	app, err := s.appRepo.GetByID(applicationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}

	if app.UserID != userID {
		return httpx.ErrForbidden()
	}

	if app.Status != domain.ApplicationStatusPending {
		return httpx.ErrBadRequest("only pending applications can be cancelled")
	}

	tour, err := s.tournamentRepo.GetByID(app.TournamentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("tournament")
		}
		return err
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return httpx.ErrBadRequest("tournament registration is closed")
	}

	return s.appRepo.UpdateStatus(applicationID, string(domain.ApplicationStatusCancelled))
}

func (s *TournamentApplicationService) UpdateStatus(applicationID, userID int64, req *tournament.UpdateApplicationStatusRequest) error {
	status := domain.ApplicationStatus(req.Status)
	if !domain.IsValidOrganizerApplicationDecision(status) {
		return httpx.ErrBadRequest("status must be one of: approved, rejected")
	}

	app, err := s.appRepo.GetByID(applicationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}

	tour, err := s.tournamentRepo.GetByID(app.TournamentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("tournament")
		}
		return err
	}

	if !isTourClubManager(tour, userID) {
		return httpx.ErrForbidden()
	}

	if app.Status == domain.ApplicationStatusCancelled {
		return httpx.ErrBadRequest("application was cancelled")
	}

	// Отмена одобрения: approved → rejected, только пока турнир ещё не начат (upcoming).
	if app.Status == domain.ApplicationStatusApproved && status == domain.ApplicationStatusRejected {
		if tour.Status != domain.TournamentStatusUpcoming {
			return httpx.ErrBadRequest("cannot change decision after tournament has started")
		}
		if err := s.tournamentRepo.RemovePlayer(app.TournamentID, app.UserID); err != nil {
			return err
		}
		if err := s.appRepo.UpdateStatus(applicationID, string(status)); err != nil {
			return err
		}
		if err := s.rebuildOpenBracket(app.TournamentID); err != nil {
			return err
		}
		s.publishTournamentParticipantsUpdated(app.TournamentID)
		s.publishTournamentBracketUpdated(app.TournamentID)
		return nil
	}

	if app.Status != domain.ApplicationStatusPending {
		return httpx.ErrBadRequest("application already processed")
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

// rebuildOpenBracket — как TournamentService.RebuildBracket: пересборка матчей при разблокированной сетке.
func (s *TournamentApplicationService) rebuildOpenBracket(tournamentID int64) error {
	bracket, err := s.tournamentRepo.GetBracketByTournamentID(tournamentID)
	if err != nil {
		return err
	}

	if bracket.IsLocked {
		return httpx.ErrBadRequest("cannot change application: bracket is locked")
	}

	participants, err := s.tournamentRepo.GetParticipants(tournamentID)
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

	if err := s.matchRepo.ReplaceByBracketID(bracket.ID, matches); err != nil {
		return err
	}
	if err := s.bracketRules.ApplyGraphLinks(*bracket, matches); err != nil {
		return err
	}
	return s.bracketRules.AutoAdvanceVirtualByes(bracket.ID)
}
