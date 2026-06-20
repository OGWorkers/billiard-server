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
	applicationUnreadScopeMyApplications           = "my_applications"
	applicationUnreadScopeManagerInvitations       = "manager_invitations"
	applicationUnreadScopeTournamentApplications = "tournament_applications"
)

type ApplicationUnreadService struct {
	unreadRepo     *repository.ApplicationUnreadRepository
	appRepo        *repository.TournamentApplicationRepository
	tournamentRepo *repository.TournamentRepository
	invRepo        *repository.ClubManagerInvitationRepository
	notifRepo      *repository.NotificationRepository
}

func NewApplicationUnreadService(
	unreadRepo *repository.ApplicationUnreadRepository,
	appRepo *repository.TournamentApplicationRepository,
	tournamentRepo *repository.TournamentRepository,
	invRepo *repository.ClubManagerInvitationRepository,
	notifRepo *repository.NotificationRepository,
) *ApplicationUnreadService {
	return &ApplicationUnreadService{
		unreadRepo:     unreadRepo,
		appRepo:        appRepo,
		tournamentRepo: tournamentRepo,
		invRepo:        invRepo,
		notifRepo:      notifRepo,
	}
}

func (s *ApplicationUnreadService) GetSummary(userID int64) (*user.ApplicationUnreadSummaryResponse, error) {
	seenMy, err := s.unreadRepo.GetMyApplicationsSeenAt(userID)
	if err != nil {
		return nil, err
	}

	myTournamentCount, err := s.appRepo.CountMyApplicationsUnreadAfter(userID, seenMy)
	if err != nil {
		return nil, err
	}
	mySubscriptionCount, err := s.notifRepo.CountSubscriptionApplicationNotificationsAfter(userID, seenMy)
	if err != nil {
		return nil, err
	}
	myClubCount, err := s.notifRepo.CountClubApplicationNotificationsAfter(userID, seenMy)
	if err != nil {
		return nil, err
	}
	myCount := myTournamentCount + mySubscriptionCount + myClubCount

	seenInv, err := s.unreadRepo.GetManagerInvitationsSeenAt(userID)
	if err != nil {
		return nil, err
	}
	invCount, err := s.invRepo.CountManagerInvitationsUnreadAfter(userID, seenInv, time.Now().UTC())
	if err != nil {
		return nil, err
	}

	organizerRows, err := s.appRepo.CountOrganizerUnreadByManager(userID)
	if err != nil {
		return nil, err
	}

	organizer := make([]user.OrganizerUnreadEntry, 0, len(organizerRows))
	for _, row := range organizerRows {
		organizer = append(organizer, user.OrganizerUnreadEntry{
			TournamentID: row.TournamentID,
			UnreadCount:  row.UnreadCount,
		})
	}

	return &user.ApplicationUnreadSummaryResponse{
		MyApplicationsUnread:       myCount,
		ManagerInvitationsUnread: invCount,
		Organizer:                  organizer,
	}, nil
}

func (s *ApplicationUnreadService) MarkSeen(userID int64, req *user.MarkApplicationSeenRequest) error {
	switch req.Scope {
	case applicationUnreadScopeMyApplications:
		return s.unreadRepo.UpsertMyApplicationsSeen(userID, time.Now().UTC())

	case applicationUnreadScopeManagerInvitations:
		return s.unreadRepo.UpsertManagerInvitationsSeen(userID, time.Now().UTC())

	case applicationUnreadScopeTournamentApplications:
		if req.TournamentID == nil {
			return httpx.ErrBadRequest("Для области tournament_applications требуется tournamentId")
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
		return httpx.ErrBadRequest("scope должен быть: my_applications, manager_invitations или tournament_applications")
	}
}
