package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/subscription"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
)

type SubscriptionPaymentService struct {
	repo *repository.SubscriptionPaymentRepository
}

func NewSubscriptionPaymentService(repo *repository.SubscriptionPaymentRepository) *SubscriptionPaymentService {
	return &SubscriptionPaymentService{repo: repo}
}

func toPaymentInfoResponse(settings *domain.SubscriptionPaymentSettings) subscription.PaymentInfoResponse {
	months := settings.NormalizedPeriodMonths()
	return subscription.PaymentInfoResponse{
		QRImageURL:   settings.QRImageURL,
		Amount:       settings.Amount,
		Currency:     settings.Currency,
		PeriodMonths: months,
		PeriodLabel:  domain.FormatSubscriptionPeriodMonths(months),
		Instructions: settings.Instructions,
	}
}

func (s *SubscriptionPaymentService) GetPaymentInfo() (subscription.PaymentInfoResponse, error) {
	settings, err := s.repo.Get()
	if err != nil {
		return subscription.PaymentInfoResponse{}, err
	}

	return toPaymentInfoResponse(settings), nil
}

func (s *SubscriptionPaymentService) UpdateSettings(req subscription.UpdatePaymentSettingsRequest) (subscription.PaymentInfoResponse, error) {
	updates := map[string]interface{}{}

	if req.QRImageURL != nil {
		if *req.QRImageURL == "" {
			return subscription.PaymentInfoResponse{}, httpx.ErrBadRequest("Укажите qrImageUrl")
		}
		updates["qr_image_url"] = *req.QRImageURL
	}
	if req.Amount != nil {
		if *req.Amount <= 0 {
			return subscription.PaymentInfoResponse{}, httpx.ErrBadRequest("Сумма должна быть положительной")
		}
		updates["amount"] = *req.Amount
	}
	if req.Currency != nil {
		if *req.Currency == "" {
			return subscription.PaymentInfoResponse{}, httpx.ErrBadRequest("Укажите валюту")
		}
		updates["currency"] = *req.Currency
	}
	if req.PeriodMonths != nil {
		if *req.PeriodMonths <= 0 {
			return subscription.PaymentInfoResponse{}, httpx.ErrBadRequest("Период должен быть положительным числом месяцев")
		}
		updates["period_months"] = *req.PeriodMonths
	}
	if req.Instructions != nil {
		if *req.Instructions == "" {
			return subscription.PaymentInfoResponse{}, httpx.ErrBadRequest("Укажите инструкцию по оплате")
		}
		updates["instructions"] = *req.Instructions
	}

	if len(updates) == 0 {
		return subscription.PaymentInfoResponse{}, httpx.ErrBadRequest("Нет данных для обновления")
	}

	if err := s.repo.Update(updates); err != nil {
		return subscription.PaymentInfoResponse{}, err
	}

	return s.GetPaymentInfo()
}
