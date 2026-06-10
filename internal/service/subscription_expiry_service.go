package service

import (
	"log"
	"time"

	"billiard-server/internal/repository"
)

type SubscriptionExpiryService struct {
	subscriptionRepo *repository.SubscriptionRepository
	interval         time.Duration
}

func NewSubscriptionExpiryService(subscriptionRepo *repository.SubscriptionRepository, interval time.Duration) *SubscriptionExpiryService {
	if interval <= 0 {
		interval = time.Hour
	}
	return &SubscriptionExpiryService{
		subscriptionRepo: subscriptionRepo,
		interval:         interval,
	}
}

func (s *SubscriptionExpiryService) Start() {
	go func() {
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		s.runOnce()

		for range ticker.C {
			s.runOnce()
		}
	}()
}

func (s *SubscriptionExpiryService) runOnce() {
	n, err := s.subscriptionRepo.ExpireDueSubscriptions(time.Now())
	if err != nil {
		log.Printf("subscription expiry job failed: %v", err)
		return
	}
	if n > 0 {
		log.Printf("subscription expiry job: expired %d subscriptions", n)
	}
}
