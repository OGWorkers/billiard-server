package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/repository"
)

type AdminService struct {
	repo             *repository.UserRepository
	appRepo          *repository.ApplicationRepository
	notificationRepo *repository.NotificationRepository
	auth             *AuthService
}

func NewAdminService(
	repo *repository.UserRepository,
	appRepo *repository.ApplicationRepository,
	notificationRepo *repository.NotificationRepository,
	auth *AuthService,
) *AdminService {
	return &AdminService{
		repo:             repo,
		appRepo:          appRepo,
		notificationRepo: notificationRepo,
		auth:             auth,
	}
}

func (s *AdminService) GetApplications(status string, page, limit int) ([]domain.ApplicationJuridical, int64, error) {
	return s.appRepo.List(status, page, limit)
}

func (s *AdminService) GetAdminStats() (map[string]int64, error) {
	users, err := s.repo.Count()
	if err != nil {
		return nil, err
	}
	totalApps, err := s.appRepo.CountApplications("")
	if err != nil {
		return nil, err
	}
	pendingApps, err := s.appRepo.CountApplications(string(domain.AppStatusPending))
	if err != nil {
		return nil, err
	}
	return map[string]int64{
		"users":               users,
		"applicationsTotal":   totalApps,
		"applicationsPending": pendingApps,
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

		if err := s.appRepo.UpdateStatusTx(tx, appID, domain.AppStatusApproved); err != nil {
			return err
		}

		return s.notificationRepo.CreateTx(
			tx,
			app.UserID,
			"Заявка одобрена",
			"Ваш аккаунт переведён в статус юридического лица",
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
