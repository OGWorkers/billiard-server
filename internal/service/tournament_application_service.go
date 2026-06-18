package service

import (
	"errors"
	"fmt"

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
	notifRepo      *repository.NotificationRepository
	bracketBuilder *BracketBuilder
	bracketRules   *BracketRulesService
	bracketRepo    *repository.BracketRepository
	matchRepo      *repository.MatchRepository
	hub            *ws.Hub
}

func NewTournamentApplicationService(
	appRepo *repository.TournamentApplicationRepository,
	tournamentRepo *repository.TournamentRepository,
	notifRepo *repository.NotificationRepository,
	bracketBuilder *BracketBuilder,
	bracketRules *BracketRulesService,
	bracketRepo *repository.BracketRepository,
	matchRepo *repository.MatchRepository,
	hub *ws.Hub,
) *TournamentApplicationService {
	return &TournamentApplicationService{
		appRepo:        appRepo,
		tournamentRepo: tournamentRepo,
		notifRepo:      notifRepo,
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
		return nil, httpx.ErrBadRequest("Регистрация на турнир закрыта")
	}

	app := mapper.ToApplicationModel(req, userID)

	if err := s.appRepo.CreateOrResubmit(app); err != nil {
		if errors.Is(err, repository.ErrTournamentApplicationDuplicateActive) {
			return nil, httpx.ErrBadRequest("Заявка уже подана")
		}
		if errors.Is(err, repository.ErrTournamentApplicationRejectedBlocked) {
			return nil, httpx.ErrBadRequest("Заявка на этот турнир была отклонена")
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
	rows, err := s.appRepo.GetByUserIDWithTournament(userID)
	if err != nil {
		return nil, err
	}

	result := make([]tournament.ApplicationResponse, 0, len(rows))
	for i := range rows {
		res := mapper.ToApplicationResponse(&rows[i].TournamentApplication)
		res.TournamentTitle = rows[i].TournamentTitle
		res.TournamentSlug = rows[i].TournamentSlug
		result = append(result, res)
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
		return httpx.ErrBadRequest("Отменить можно только заявку в статусе ожидания")
	}

	tour, err := s.tournamentRepo.GetByID(app.TournamentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("tournament")
		}
		return err
	}

	if tour.Status != domain.TournamentStatusUpcoming {
		return httpx.ErrBadRequest("Регистрация на турнир закрыта")
	}

	return s.appRepo.UpdateStatus(applicationID, string(domain.ApplicationStatusCancelled))
}

func (s *TournamentApplicationService) UpdateStatus(applicationID, userID int64, req *tournament.UpdateApplicationStatusRequest) error {
	status := domain.ApplicationStatus(req.Status)
	if !domain.IsValidOrganizerApplicationDecision(status) {
		return httpx.ErrBadRequest("Статус должен быть: approved или rejected")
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
		return httpx.ErrBadRequest("Заявка была отменена")
	}

	// Отмена одобрения: approved → rejected, только пока турнир ещё не начат (upcoming).
	if app.Status == domain.ApplicationStatusApproved && status == domain.ApplicationStatusRejected {
		if tour.Status != domain.TournamentStatusUpcoming {
			return httpx.ErrBadRequest("Нельзя изменить решение после начала турнира")
		}
		if err := s.tournamentRepo.RemovePlayer(app.TournamentID, app.UserID); err != nil {
			return err
		}
		if err := s.appRepo.UpdateStatus(applicationID, string(status)); err != nil {
			return err
		}
		if err := s.clearOpenBracket(app.TournamentID); err != nil {
			return err
		}
		if err := s.notifyApplicationStatusChange(app.UserID, tour, status); err != nil {
			return err
		}
		s.publishTournamentParticipantsUpdated(app.TournamentID)
		s.publishTournamentBracketUpdated(app.TournamentID)
		return nil
	}

	// Одобрение после отказа: rejected → approved, только пока турнир ещё не начат (upcoming).
	if app.Status == domain.ApplicationStatusRejected && status == domain.ApplicationStatusApproved {
		if tour.Status != domain.TournamentStatusUpcoming {
			return httpx.ErrBadRequest("Нельзя изменить решение после начала турнира")
		}
		if err := s.appRepo.UpdateStatus(applicationID, string(status)); err != nil {
			return err
		}
		if err := s.addApprovedPlayer(app.TournamentID, app.UserID); err != nil {
			return err
		}
		if err := s.notifyApplicationStatusChange(app.UserID, tour, status); err != nil {
			return err
		}
		s.publishTournamentParticipantsUpdated(app.TournamentID)
		s.publishTournamentBracketUpdated(app.TournamentID)
		return nil
	}

	if app.Status != domain.ApplicationStatusPending {
		return httpx.ErrBadRequest("Заявка уже обработана")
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

	if err := s.notifyApplicationStatusChange(app.UserID, tour, status); err != nil {
		return err
	}

	return nil
}

func (s *TournamentApplicationService) notifyApplicationStatusChange(
	userID int64,
	tour *domain.Tournament,
	status domain.ApplicationStatus,
) error {
	if s.notifRepo == nil {
		return nil
	}

	var title, message string
	switch status {
	case domain.ApplicationStatusApproved:
		title = domain.TournamentApplicationApprovedTitle
		message = fmt.Sprintf("Ваша заявка на участие в турнире «%s» была одобрена", tour.Title)
	case domain.ApplicationStatusRejected:
		title = domain.TournamentApplicationRejectedTitle
		message = fmt.Sprintf("Ваша заявка на участие в турнире «%s» была отклонена", tour.Title)
	default:
		return nil
	}

	if err := s.notifRepo.Create(userID, title, message); err != nil {
		return err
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

	// Roster changed — drop generated matches so the organizer regenerates the bracket.
	return s.matchRepo.DeleteByBracketID(bracket.ID)
}

// clearOpenBracket drops generated matches of an unlocked bracket so the
// organizer regenerates it after the roster changed.
func (s *TournamentApplicationService) clearOpenBracket(tournamentID int64) error {
	bracket, err := s.tournamentRepo.GetBracketByTournamentID(tournamentID)
	if err != nil {
		return err
	}

	if bracket.IsLocked {
		return httpx.ErrBadRequest("Нельзя изменить заявку: сетка заблокирована")
	}

	return s.matchRepo.DeleteByBracketID(bracket.ID)
}
