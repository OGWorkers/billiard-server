package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
)

type NotificationService struct {
	repo *repository.NotificationRepository
}

func NewNotificationService(repo *repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) ListByUser(userID int64) ([]domain.Notification, error) {
	return s.repo.ListByUser(userID)
}

func (s *NotificationService) ListSubscriptionApplicationsByUser(userID int64) ([]domain.Notification, error) {
	return s.repo.ListSubscriptionApplicationsByUser(userID)
}

func (s *NotificationService) ListTournamentApplicationsByUser(userID int64) ([]domain.Notification, error) {
	return s.repo.ListTournamentApplicationsByUser(userID)
}

func (s *NotificationService) ListClubApplicationsByUser(userID int64) ([]domain.Notification, error) {
	return s.repo.ListClubApplicationsByUser(userID)
}

func (s *NotificationService) MarkAsRead(userID, id int64) error {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if item.UserID != userID {
		return httpx.ErrForbidden()
	}
	return s.repo.MarkAsRead(id)
}
