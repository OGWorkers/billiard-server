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
	subscriptionPaymentRepo *repository.SubscriptionPaymentRepository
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
	subscriptionPaymentRepo *repository.SubscriptionPaymentRepository,
	auth *AuthService,
) *AdminService {
	return &AdminService{
		repo:                    repo,
		appRepo:                 appRepo,
		notificationRepo:        notificationRepo,
		clubRepo:                clubRepo,
		tournamentRepo:          tournamentRepo,
		announcementRepo:        announcementRepo,
		subscriptionRepo:        subscriptionRepo,
		subscriptionPaymentRepo: subscriptionPaymentRepo,
		auth:                    auth,
	}
}

func (s *AdminService) GetApplications(status string, page, limit int) ([]admin.JuridicalApplicationItem, int64, error) {
	apps, total, err := s.appRepo.List(status, page, limit)
	if err != nil {
		return nil, 0, err
	}
	items := make([]admin.JuridicalApplicationItem, 0, len(apps))
	for i := range apps {
		item := mapper.ToJuridicalApplicationItem(&apps[i])
		if sub, _ := s.subscriptionRepo.GetByUserID(apps[i].UserID); sub != nil {
			item.SubscriptionStatus = string(sub.Status)
		}
		items = append(items, item)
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

func (s *AdminService) Login(email, password string) (string, string, error) {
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

	if app.Plan == domain.AppPlanTrial {
		return s.approveTrialApplication(app)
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

// approveTrialApplication активирует бесплатный пробный период сразу после
// одобрения данных — без шага QR-оплаты. Доступно только новым пользователям.
func (s *AdminService) approveTrialApplication(app *domain.ApplicationJuridical) error {
	existingSub, _ := s.subscriptionRepo.GetByUserID(app.UserID)
	if existingSub != nil {
		return httpx.ErrBadRequest("пробный период доступен только новым пользователям")
	}

	now := time.Now()
	trialEnd := now.AddDate(0, 0, trialDays)
	sub := &domain.Subscription{
		UserID:           app.UserID,
		OrganizationName: app.OrganizationName,
		OrganizationType: app.OrganizationType,
		OrganizationCode: app.OrganizationCode,
		StartedAt:        now,
		Status:           domain.SubscriptionTrialing,
		TrialEndsAt:      &trialEnd,
		ExpiresAt:        &trialEnd,
	}
	notifyBody := fmt.Sprintf("Заявка одобрена. Пробный период активирован: %d дней бесплатно.", trialDays)

	return s.activateSubscription(app, sub, "", "Пробный период активирован", notifyBody)
}

func (s *AdminService) ConfirmApplicationPayment(appID int64, comment string) error {
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}
	if app.Status != domain.AppStatusPaymentPending && app.Status != domain.AppStatusAwaitingPayment {
		return httpx.ErrBadRequest("заявка не ожидает подтверждения оплаты")
	}

	existingSub, _ := s.subscriptionRepo.GetByUserID(app.UserID)

	periodMonths := 1
	if settings, err := s.subscriptionPaymentRepo.Get(); err == nil {
		periodMonths = settings.NormalizedPeriodMonths()
	}
	periodLabel := domain.FormatSubscriptionPeriodMonths(periodMonths)
	periodDays := domain.SubscriptionPeriodDays(periodMonths)

	now := time.Now()
	startedAt := now
	base := now
	notifyBody := fmt.Sprintf("Оплата подтверждена. Подписка оформлена на %s.", periodLabel)
	if existingSub != nil {
		startedAt = existingSub.StartedAt
		if existingSub.ExpiresAt != nil && existingSub.ExpiresAt.After(now) {
			base = *existingSub.ExpiresAt
			notifyBody = fmt.Sprintf("Оплата подтверждена. К оставшемуся сроку добавлен %s.", periodLabel)
		} else {
			notifyBody = fmt.Sprintf("Оплата подтверждена. Подписка продлена на %s.", periodLabel)
		}
	}
	expiresAt := base.AddDate(0, 0, periodDays)
	sub := &domain.Subscription{
		UserID:           app.UserID,
		OrganizationName: app.OrganizationName,
		OrganizationType: app.OrganizationType,
		OrganizationCode: app.OrganizationCode,
		StartedAt:        startedAt,
		Status:           domain.SubscriptionActive,
		ExpiresAt:        &expiresAt,
	}
	if existingSub != nil {
		sub.TrialEndsAt = existingSub.TrialEndsAt
	}

	return s.activateSubscription(app, sub, comment, "Подписка активирована", notifyBody)
}

// activateSubscription переводит заявителя в юрлицо, привязывает клуб, создаёт
// или обновляет подписку и одобряет заявку. Используется и пробным периодом
// (на этапе одобрения данных), и подтверждением оплаты.
func (s *AdminService) activateSubscription(
	app *domain.ApplicationJuridical,
	sub *domain.Subscription,
	comment, notifyTitle, notifyBody string,
) error {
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

		if err := s.subscriptionRepo.UpsertTx(tx, sub); err != nil {
			return err
		}

		updates := map[string]interface{}{"status": domain.AppStatusApproved}
		if comment != "" {
			updates["admin_comment"] = comment
		}
		if err := tx.Model(&domain.ApplicationJuridical{}).Where("id = ?", app.ID).Updates(updates).Error; err != nil {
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
