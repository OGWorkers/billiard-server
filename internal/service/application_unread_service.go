package service

import (
	"errors"
	"time"

	"billiard-server/internal/dto/user"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"

	"gorm.io/gorm"
)

const (
	applicationUnreadScopeMyApplications          = "my_applications"
	applicationUnreadScopeTournamentApplications = "tournament_applications"
)

type ApplicationUnreadService struct {
	unreadRepo     *repository.ApplicationUnreadRepository
	appRepo        *repository.TournamentApplicationRepository
	tournamentRepo *repository.TournamentRepository
}

func NewApplicationUnreadService(
	unreadRepo *repository.ApplicationUnreadRepository,
	appRepo *repository.TournamentApplicationRepository,
	tournamentRepo *repository.TournamentRepository,
) *ApplicationUnreadService {
	return &ApplicationUnreadService{
		unreadRepo:     unreadRepo,
		appRepo:        appRepo,
		tournamentRepo: tournamentRepo,
	}
}

func (s *ApplicationUnreadService) GetSummary(userID int64) (*user.ApplicationUnreadSummaryResponse, error) {
	seenMy, err := s.unreadRepo.GetMyApplicationsSeenAt(userID)
	if err != nil {
		return nil, err
	}

	myCount, err := s.appRepo.CountRespondedApplicationsAfter(userID, seenMy)
	if err != nil {
		return nil, err
	}

	tournamentIDs, err := s.tournamentRepo.ListManagedTournamentIDs(userID)
	if err != nil {
		return nil, err
	}

	organizer := make([]user.OrganizerUnreadEntry, 0)
	for _, tid := range tournamentIDs {
		seenT, err := s.unreadRepo.GetOrganizerSeenAt(userID, tid)
		if err != nil {
			return nil, err
		}
		n, err := s.appRepo.CountPendingApplicationsCreatedAfter(tid, seenT)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			organizer = append(organizer, user.OrganizerUnreadEntry{
				TournamentID: tid,
				UnreadCount:  n,
			})
		}
	}

	return &user.ApplicationUnreadSummaryResponse{
		MyApplicationsUnread: myCount,
		Organizer:            organizer,
	}, nil
}

func (s *ApplicationUnreadService) MarkSeen(userID int64, req *user.MarkApplicationSeenRequest) error {
	switch req.Scope {
	case applicationUnreadScopeMyApplications:
		return s.unreadRepo.UpsertMyApplicationsSeen(userID, time.Now().UTC())

	case applicationUnreadScopeTournamentApplications:
		if req.TournamentID == nil {
			return httpx.ErrBadRequest("tournamentId is required for tournament_applications scope")
		}
		tour, err := s.tournamentRepo.GetByID(*req.TournamentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return httpx.ErrNotFound("tournament")
			}
			return err
		}
		if !isTourClubManager(tour, userID) {
			return httpx.ErrForbidden()
		}
		return s.unreadRepo.UpsertOrganizerSeen(userID, *req.TournamentID, time.Now().UTC())

	default:
		return httpx.ErrBadRequest("scope must be my_applications or tournament_applications")
	}
}
