package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/repository"
)

type AdminService struct {
	repo    *repository.UserRepository
	appRepo *repository.ApplicationRepository
}

func NewAdminService(repo *repository.UserRepository, appRepo *repository.ApplicationRepository) *AdminService {
	return &AdminService{
		repo:    repo,
		appRepo: appRepo,
	}
}

func (s *AdminService) ApproveApplication(appID int64) error {
	// 1. Находим заявку
	app, err := s.appRepo.GetByID(appID)
	if err != nil {
		return err
	}

	return s.repo.Transaction(func(txRepo *repository.UserRepository) error {
		// 2. Обновляем тип пользователя
		err := txRepo.Update(app.UserID, map[string]interface{}{
			"type":                domain.UserTypeJuridical,
			"organization_name":   app.OrganizationName,
			"organization_code":   app.OrganizationCode,
			"organization_type":   app.OrganizationType,
		})
		if err != nil {
			return err
		}

		// 3. Привязываем его к клубу (если ClubID не nil)
		if app.ClubID != nil {
			if err := txRepo.AddUserToClub(app.UserID, *app.ClubID); err != nil {
				return err
			}
		}

		// 4. Закрываем заявку
		return s.appRepo.UpdateStatus(appID, domain.AppStatusApproved)
	})
}