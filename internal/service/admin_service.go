package service

import (
	"fmt"
	"time"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/admin"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
)

// trialDays — длительность бесплатного пробного периода подписки.
const trialDays = 14

type AdminService struct {
	repo             *repository.UserRepository
	appRepo          *repository.ApplicationRepository
	notificationRepo *repository.NotificationRepository
	clubRepo         *repository.ClubRepository
	tournamentRepo   *repository.TournamentRepository
	announcementRepo *repository.AnnouncementRepository
	subscriptionRepo *repository.SubscriptionRepository
	auth             *AuthService
}

func NewAdminService(
	repo *repository.UserRepository,
	appRepo *repository.ApplicationRepository,
	notificationRepo *repository.NotificationRepository,
	clubRepo *repository.ClubRepository,
	tournamentRepo *repository.TournamentRepository,
	announcementRepo *repository.AnnouncementRepository,
	subscriptionRepo *repository.SubscriptionRepository,
	auth *AuthService,
) *AdminService {
	return &AdminService{
		repo:             repo,
		appRepo:          appRepo,
		notificationRepo: notificationRepo,
		clubRepo:         clubRepo,
		tournamentRepo:   tournamentRepo,
		announcementRepo: announcementRepo,
		subscriptionRepo: subscriptionRepo,
		auth:             auth,
	}
}

func (s *AdminService) GetApplications(status string, page, limit int) ([]admin.JuridicalApplicationItem, int64, error) {
	apps, total, err := s.appRepo.List(status, page, limit)
	if err != nil {
		return nil, 0, err
	}
	items := make([]admin.JuridicalApplicationItem, 0, len(apps))
	for i := range apps {
		items = append(items, mapper.ToJuridicalApplicationItem(&apps[i]))
	}
	return items, total, nil
}

func (s *AdminService) GetAdminStats() (*admin.AdminStatsResponse, error) {
	usersTotal, err := s.repo.Count()
	if err != nil {
		return nil, err
	}
	usersPhysical, err := s.repo.CountByType(domain.UserTypePhysical)
	if err != nil {
		return nil, err
	}
	usersJuridical, err := s.repo.CountByType(domain.UserTypeJuridical)
	if err != nil {
		return nil, err
	}

	clubsTotal, err := s.clubRepo.Count()
	if err != nil {
		return nil, err
	}
	clubsActive, err := s.clubRepo.CountWithTournaments()
	if err != nil {
		return nil, err
	}

	tournamentsTotal, err := s.tournamentRepo.Count()
	if err != nil {
		return nil, err
	}
	tournamentsUpcoming, err := s.tournamentRepo.CountByStatus(domain.TournamentStatusUpcoming)
	if err != nil {
		return nil, err
	}
	tournamentsOngoing, err := s.tournamentRepo.CountByStatus(domain.TournamentStatusOngoing)
	if err != nil {
		return nil, err
	}
	tournamentsFinished, err := s.tournamentRepo.CountByStatus(domain.TournamentStatusFinished)
	if err != nil {
		return nil, err
	}

	announcementsTotal, err := s.announcementRepo.Count()
	if err != nil {
		return nil, err
	}
	announcementsActive, err := s.announcementRepo.CountByStatus(domain.AnnouncementStatusActive)
	if err != nil {
		return nil, err
	}
	announcementsInactive, err := s.announcementRepo.CountByStatus(domain.AnnouncementStatusInactive)
	if err != nil {
		return nil, err
	}

	return &admin.AdminStatsResponse{
		Users: admin.UsersStats{
			Total:      usersTotal,
			Individual: usersPhysical,
			Juridical:  usersJuridical,
		},
		Clubs: admin.ClubsStats{
			Total:    clubsTotal,
			Active:   clubsActive,
			Inactive: clubsTotal - clubsActive,
		},
		Tournaments: admin.TournamentsStats{
			Total:    tournamentsTotal,
			Upcoming: tournamentsUpcoming,
			Ongoing:  tournamentsOngoing,
			Finished: tournamentsFinished,
		},
		Announcments: admin.AnnouncmentsStats{
			Total:    announcementsTotal,
			Active:   announcementsActive,
			Inactive: announcementsInactive,
		},
	}, nil
}

func (s *AdminService) Login(email, password string) (string, error) {
	return s.auth.AdminLogin(email, password)
}

func (s *AdminService) ApproveApplication(appID int64) error {
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		return err
	}

	var notifyTitle = "Заявка одобрена"
	var notifyBody string

	return s.repo.Transaction(func(txRepo *repository.UserRepository) error {
		if err := txRepo.Update(app.UserID, map[string]interface{}{
			"type":              domain.UserTypeJuridical,
			"organization_name": app.OrganizationName,
			"organization_code": app.OrganizationCode,
			"organization_type": app.OrganizationType,
		}); err != nil {
			return err
		}

		if app.ClubID != nil {
			if err := txRepo.AddUserToClub(app.UserID, *app.ClubID); err != nil {
				return err
			}
		}

		tx := txRepo.GetDB()

		now := time.Now()
		trialEnd := now.AddDate(0, 0, trialDays)
		sub := &domain.Subscription{
			UserID:           app.UserID,
			Status:           domain.SubscriptionTrialing,
			OrganizationName: app.OrganizationName,
			OrganizationType: app.OrganizationType,
			OrganizationCode: app.OrganizationCode,
			StartedAt:        now,
			TrialEndsAt:      &trialEnd,
			ExpiresAt:        &trialEnd,
		}
		if err := s.subscriptionRepo.UpsertTx(tx, sub); err != nil {
			return err
		}

		if err := s.appRepo.UpdateStatusTx(tx, appID, domain.AppStatusApproved); err != nil {
			return err
		}

		notifyBody = fmt.Sprintf("Подписка оформлена: %d дней бесплатно, далее помесячно.", trialDays)
		if app.ClubID != nil {
			clubName := ""
			if app.Club != nil && app.Club.Name != "" {
				clubName = app.Club.Name
			} else {
				var c domain.Club
				if err := txRepo.GetDB().First(&c, *app.ClubID).Error; err == nil {
					clubName = c.Name
				}
			}
			if clubName != "" {
				notifyBody += fmt.Sprintf(" Вы добавлены в клуб «%s».", clubName)
			} else {
				notifyBody += " Вы прикреплены к клубу, указанному в заявке."
			}
		}

		return s.notificationRepo.CreateTx(
			tx,
			app.UserID,
			notifyTitle,
			notifyBody,
		)
	})
}

func (s *AdminService) RejectApplication(appID int64, comment string) error {
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		return err
	}

	return s.repo.Transaction(func(txRepo *repository.UserRepository) error {
		tx := txRepo.GetDB()

		if err := s.appRepo.UpdateStatusWithCommentTx(tx, appID, domain.AppStatusRejected, comment); err != nil {
			return err
		}

		return s.notificationRepo.CreateTx(tx, app.UserID, "Заявка отклонена", comment)
	})
}
