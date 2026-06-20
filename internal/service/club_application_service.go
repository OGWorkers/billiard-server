package service

import (
	"encoding/json"
	"errors"
	"fmt"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/admin"
	clubdto "billiard-server/internal/dto/club"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"

	"gorm.io/gorm"
)

type ClubApplicationService struct {
	repo             *repository.ClubApplicationRepository
	clubService      *ClubService
	subscriptionRepo *repository.SubscriptionRepository
	notificationRepo *repository.NotificationRepository
	userRepo         *repository.UserRepository
}

func NewClubApplicationService(
	repo *repository.ClubApplicationRepository,
	clubService *ClubService,
	subscriptionRepo *repository.SubscriptionRepository,
	notificationRepo *repository.NotificationRepository,
	userRepo *repository.UserRepository,
) *ClubApplicationService {
	return &ClubApplicationService{
		repo:             repo,
		clubService:      clubService,
		subscriptionRepo: subscriptionRepo,
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
	}
}

func (s *ClubApplicationService) requireActiveSubscription(userID int64) error {
	return requireActiveOrganizerSubscription(s.subscriptionRepo, userID)
}

func marshalBranches(branches []clubdto.CreateClubAdditionalBranchRequest) (string, error) {
	if len(branches) == 0 {
		return "", nil
	}
	payload := make([]domain.ClubApplicationBranch, 0, len(branches))
	for _, b := range branches {
		payload = append(payload, domain.ClubApplicationBranch{
			City:         b.City,
			Address:      b.Address,
			ContactPhone: b.ContactPhone,
			Latitude:     b.Latitude,
			Longitude:    b.Longitude,
		})
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func branchesFromJSON(raw string) []clubdto.CreateClubAdditionalBranchRequest {
	branches := make([]clubdto.CreateClubAdditionalBranchRequest, 0)
	if raw == "" {
		return branches
	}
	var payload []domain.ClubApplicationBranch
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return branches
	}
	for _, b := range payload {
		branches = append(branches, clubdto.CreateClubAdditionalBranchRequest{
			City:         b.City,
			Address:      b.Address,
			ContactPhone: b.ContactPhone,
			Latitude:     b.Latitude,
			Longitude:    b.Longitude,
		})
	}
	return branches
}

func (s *ClubApplicationService) Submit(userID int64, req *clubdto.CreateClubRequest) (*clubdto.ClubApplicationResponse, error) {
	if err := s.requireActiveSubscription(userID); err != nil {
		return nil, err
	}

	hasActive, err := s.repo.HasActiveByUser(userID)
	if err != nil {
		return nil, err
	}
	if hasActive {
		return nil, httpx.ErrBadRequest("У вас уже есть заявка на создание клуба на рассмотрении")
	}

	branchesJSON, err := marshalBranches(req.Branches)
	if err != nil {
		return nil, err
	}

	app := &domain.ApplicationClub{
		UserID:       userID,
		Status:       domain.AppStatusPendingReview,
		Name:         req.Name,
		Description:  req.Description,
		CountryCode:  req.CountryCode,
		City:         req.City,
		Address:      req.Address,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		ContactPhone: req.ContactPhone,
		BranchesJSON: branchesJSON,
	}
	if err := s.repo.Create(app); err != nil {
		return nil, err
	}

	resp := mapper.ToClubApplicationResponse(app)
	return &resp, nil
}

func (s *ClubApplicationService) GetMy(userID int64) (*clubdto.ClubApplicationResponse, error) {
	app, err := s.repo.GetLatestByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	resp := mapper.ToClubApplicationResponse(app)
	return &resp, nil
}

func (s *ClubApplicationService) CancelMy(userID int64) error {
	return s.repo.CancelPendingForUser(userID)
}

func (s *ClubApplicationService) ListForAdmin(status string, page, limit int) ([]admin.ClubApplicationItem, int64, error) {
	apps, total, err := s.repo.List(status, page, limit)
	if err != nil {
		return nil, 0, err
	}
	items := make([]admin.ClubApplicationItem, 0, len(apps))
	for i := range apps {
		items = append(items, mapper.ToClubApplicationItem(&apps[i]))
	}
	return items, total, nil
}

func (s *ClubApplicationService) UpdateAdmin(appID int64, action, comment string) error {
	switch action {
	case "approve":
		return s.Approve(appID, comment)
	case "reject":
		return s.Reject(appID, comment)
	default:
		return httpx.ErrBadRequest("Недопустимое действие")
	}
}

func (s *ClubApplicationService) Approve(appID int64, comment string) error {
	app, err := s.repo.GetByID(appID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}
	if app.Status != domain.AppStatusPendingReview {
		return httpx.ErrBadRequest("заявка не на проверке")
	}

	createReq := &clubdto.CreateClubRequest{
		Name:         app.Name,
		Description:  app.Description,
		CountryCode:  app.CountryCode,
		City:         app.City,
		Address:      app.Address,
		Latitude:     app.Latitude,
		Longitude:    app.Longitude,
		ContactPhone: app.ContactPhone,
		Branches:     branchesFromJSON(app.BranchesJSON),
	}

	created, err := s.clubService.CreateClub(createReq, app.UserID)
	if err != nil {
		return err
	}

	return s.userRepo.Transaction(func(txRepo *repository.UserRepository) error {
		tx := txRepo.GetDB()
		clubID := created.ID
		if err := s.repo.UpdateStatusWithCommentTx(tx, appID, domain.AppStatusApproved, comment, &clubID); err != nil {
			return err
		}
		body := fmt.Sprintf("Клуб «%s» создан и доступен в вашем профиле.", app.Name)
		if comment != "" {
			body = comment
		}
		return s.notificationRepo.CreateTx(tx, app.UserID, "Заявка на клуб одобрена", body)
	})
}

func (s *ClubApplicationService) Reject(appID int64, comment string) error {
	app, err := s.repo.GetByID(appID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("application")
		}
		return err
	}
	if app.Status != domain.AppStatusPendingReview {
		return httpx.ErrBadRequest("заявку можно отклонить только на этапе проверки")
	}

	msg := comment
	if msg == "" {
		msg = "Заявка на создание клуба отклонена администратором."
	}

	return s.userRepo.Transaction(func(txRepo *repository.UserRepository) error {
		tx := txRepo.GetDB()
		if err := s.repo.UpdateStatusWithCommentTx(tx, appID, domain.AppStatusRejected, comment, nil); err != nil {
			return err
		}
		return s.notificationRepo.CreateTx(tx, app.UserID, "Заявка на клуб отклонена", msg)
	})
}
