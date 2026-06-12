package service

import (
	"errors"
	"fmt"
	"time"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/admin"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"

	"gorm.io/gorm"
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

func (s *AdminService) UpdateApplication(appID int64, action, comment string) error {
	switch action {
	case "approve_data":
		return s.ApproveApplicationData(appID)
	case "reject":
		return s.RejectApplication(appID, comment)
	case "confirm_payment":
		return s.ConfirmApplicationPayment(appID, comment)
	case "reject_payment":
		return s.RejectApplicationPayment(appID, comment)
	default:
		return httpx.ErrBadRequest("Недопустимое действие")
	}
}

func (s *AdminService) ApproveApplicationData(appID int64) error {
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}
	if app.Status != domain.AppStatusPendingReview {
		return httpx.ErrBadRequest("заявка не на проверке данных")
	}

	return s.repo.Transaction(func(txRepo *repository.UserRepository) error {
		tx := txRepo.GetDB()

		if err := s.appRepo.UpdateStatusTx(tx, appID, domain.AppStatusAwaitingPayment); err != nil {
			return err
		}

		return s.notificationRepo.CreateTx(
			tx,
			app.UserID,
			"Данные одобрены",
			"Данные одобрены, оплатите подписку по QR-коду.",
		)
	})
}

func (s *AdminService) ConfirmApplicationPayment(appID int64, comment string) error {
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}
	if app.Status != domain.AppStatusPaymentPending {
		return httpx.ErrBadRequest("заявка не ожидает подтверждения оплаты")
	}

	existingSub, _ := s.subscriptionRepo.GetByUserID(app.UserID)
	isFirstPayment := existingSub == nil

	var notifyTitle = "Подписка активирована"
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

		sub := &domain.Subscription{
			UserID:           app.UserID,
			OrganizationName: app.OrganizationName,
			OrganizationType: app.OrganizationType,
			OrganizationCode: app.OrganizationCode,
			StartedAt:        now,
		}

		if isFirstPayment {
			trialEnd := now.AddDate(0, 0, trialDays)
			sub.Status = domain.SubscriptionTrialing
			sub.TrialEndsAt = &trialEnd
			sub.ExpiresAt = &trialEnd
			notifyBody = fmt.Sprintf("Подписка оформлена: %d дней бесплатно, далее помесячно.", trialDays)
		} else {
			expiresAt := now.AddDate(0, 1, 0)
			sub.Status = domain.SubscriptionActive
			sub.TrialEndsAt = existingSub.TrialEndsAt
			sub.ExpiresAt = &expiresAt
			notifyBody = "Оплата подтверждена. Подписка продлена на 1 месяц."
		}

		if err := s.subscriptionRepo.UpsertTx(tx, sub); err != nil {
			return err
		}

		updates := map[string]interface{}{"status": domain.AppStatusApproved}
		if comment != "" {
			updates["admin_comment"] = comment
		}
		if err := tx.Model(&domain.ApplicationJuridical{}).Where("id = ?", appID).Updates(updates).Error; err != nil {
			return err
		}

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
			}
		}

		return s.notificationRepo.CreateTx(tx, app.UserID, notifyTitle, notifyBody)
	})
}

func (s *AdminService) RejectApplicationPayment(appID int64, comment string) error {
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}
	if app.Status != domain.AppStatusPaymentPending {
		return httpx.ErrBadRequest("заявка не ожидает подтверждения оплаты")
	}

	msg := comment
	if msg == "" {
		msg = "Оплата не найдена. Проверьте реквизиты и попробуйте снова."
	}

	return s.repo.Transaction(func(txRepo *repository.UserRepository) error {
		tx := txRepo.GetDB()

		if err := s.appRepo.UpdateStatusWithCommentTx(tx, appID, domain.AppStatusPaymentRejected, comment); err != nil {
			return err
		}

		return s.notificationRepo.CreateTx(tx, app.UserID, "Оплата не подтверждена", msg)
	})
}

func (s *AdminService) RejectApplication(appID int64, comment string) error {
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}
	if app.Status != domain.AppStatusPendingReview {
		return httpx.ErrBadRequest("заявку можно отклонить только на этапе проверки данных")
	}

	return s.repo.Transaction(func(txRepo *repository.UserRepository) error {
		tx := txRepo.GetDB()

		if err := s.appRepo.UpdateStatusWithCommentTx(tx, appID, domain.AppStatusRejected, comment); err != nil {
			return err
		}

		return s.notificationRepo.CreateTx(tx, app.UserID, "Заявка отклонена", comment)
	})
}
