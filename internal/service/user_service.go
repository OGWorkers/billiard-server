package service

import (
	"billiard-server/internal/domain"
	domain_dto "billiard-server/internal/domain/dto/user"
	auth_dto "billiard-server/internal/dto/auth"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/dto/user_settings"
	"billiard-server/internal/geo"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type UserService struct {
	repo             *repository.UserRepository
	appRepo          *repository.ApplicationRepository
	clubRepo         *repository.ClubRepository
	geoService       *geo.GeoService
	playerStatsRepo  *repository.PlayerStatsRepository
	subscriptionRepo *repository.SubscriptionRepository
}

func NewUserService(
	r *repository.UserRepository,
	appRepo *repository.ApplicationRepository,
	clubRepo *repository.ClubRepository,
	geo *geo.GeoService,
	playerStats *repository.PlayerStatsRepository,
	subscriptionRepo *repository.SubscriptionRepository,
) *UserService {
	return &UserService{
		repo:             r,
		appRepo:          appRepo,
		clubRepo:         clubRepo,
		geoService:       geo,
		playerStatsRepo:  playerStats,
		subscriptionRepo: subscriptionRepo,
	}
}

// resolveSubscription загружает подписку пользователя и лениво обрабатывает
// истечение: если срок прошёл — помечает подписку expired и снимает бизнес-тип.
func (s *UserService) resolveSubscription(u *domain.User) *domain.Subscription {
	if s.subscriptionRepo == nil {
		return nil
	}
	sub, err := s.subscriptionRepo.GetByUserID(u.ID)
	if err != nil || sub == nil {
		return nil
	}

	now := time.Now()
	if !sub.IsActive(now) &&
		sub.Status != domain.SubscriptionExpired &&
		sub.Status != domain.SubscriptionCancelled {
		_ = s.subscriptionRepo.UpdateStatus(u.ID, domain.SubscriptionExpired)
		sub.Status = domain.SubscriptionExpired
	}

	return sub
}

func buildSubscriptionResponse(sub *domain.Subscription) *user.SubscriptionResponse {
	if sub == nil {
		return nil
	}
	now := time.Now()
	resp := &user.SubscriptionResponse{
		Status:           string(sub.Status),
		IsActive:         sub.IsActive(now),
		TrialEndsAt:      sub.TrialEndsAt,
		ExpiresAt:        sub.ExpiresAt,
		OrganizationName: sub.OrganizationName,
		OrganizationType: sub.OrganizationType,
		OrganizationCode: sub.OrganizationCode,
	}
	if sub.ExpiresAt != nil {
		days := int(sub.ExpiresAt.Sub(now).Hours() / 24)
		if days < 0 {
			days = 0
		}
		resp.DaysLeft = &days
	}
	return resp
}

func (s *UserService) CreateUser(req auth_dto.RegisterRequest, passwordHash string) (user.UserProfileResponse, error) {

	var result domain.User

	err := s.repo.WithTx(func(tx *gorm.DB) error {

		userModel := mapper.ToUserModel(req, passwordHash, time.Now(), domain.UserType(req.UserType))

		created, err := s.repo.Create(tx, userModel)
		if err != nil {
			return err
		}

		if err := s.repo.InitStats(tx, created.ID); err != nil {
			return err
		}

		if err := s.repo.InitSettings(tx, created.ID); err != nil {
			return err
		}

		result = *created
		return nil
	})

	if err != nil {
		return user.UserProfileResponse{}, err
	}

	var countryName = s.geoService.GetCountryName(result.CountryCode)

	return mapper.ToUserProfile(result, countryName, nil), nil
}

func (s *UserService) GetByID(id int64) (user.UserProfileResponse, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	var countryName = s.geoService.GetCountryName(u.CountryCode)

	recent, err := s.loadRecentRatingByCategory(id, u)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	sub := s.resolveSubscription(u)

	resp := mapper.ToUserProfile(*u, countryName, recent)
	resp.Subscription = buildSubscriptionResponse(sub)

	return resp, nil
}

func (s *UserService) GetMySettings(userID int64) (user_settings.UserMeSettingsResponse, error) {
	u, err := s.repo.GetByID(userID)
	if err != nil {
		return user_settings.UserMeSettingsResponse{}, err
	}
	return user_settings.UserMeSettingsResponse{
		Email:           u.Email,
		Phone:           u.Phone,
		ShowEmail:       u.Settings.ShowEmail,
		ShowPhoneNumber: u.Settings.ShowPhoneNumber,
	}, nil
}

func (s *UserService) loadRecentRatingByCategory(userID int64, u *domain.User) (map[int64]repository.RatingRecentAggregate, error) {
	catIDs := make([]int64, 0, len(u.Stats))
	for _, st := range u.Stats {
		catIDs = append(catIDs, st.RatingCategoryID)
	}
	if len(catIDs) == 0 {
		return nil, nil
	}
	return s.playerStatsRepo.GetRecentRatingAggregatesForUser(userID, catIDs)
}

func (s *UserService) Update(id int64, req user.UserUpdateRequest) (user.UserProfileResponse, error) {

	patch := domain_dto.UserUpdatePatch{
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		MiddleName: req.MiddleName,
		PhotoURL:   req.PhotoURL,
		BirthDate:  req.BirthDate,
		Email:      req.Email,
		Phone:      req.Phone,
		Gender:     req.Gender,
		Country:    req.Country,
		City:       req.City,
	}

	if _, err := s.repo.UpdateProfile(id, patch); err != nil {
		return user.UserProfileResponse{}, err
	}

	u, err := s.repo.GetByID(id)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	var countryName = s.geoService.GetCountryName(u.CountryCode)

	recent, err := s.loadRecentRatingByCategory(id, u)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	return mapper.ToUserProfile(*u, countryName, recent), nil
}

func (s *UserService) UpdateSettings(userID int64, req user_settings.UserSettingsUpdateRequest) (user_settings.UserMeSettingsResponse, error) {
	if _, err := s.repo.UpdateSettings(userID, req); err != nil {
		return user_settings.UserMeSettingsResponse{}, err
	}
	return s.GetMySettings(userID)
}

func (s *UserService) SubmitApplication(userID int64, req user.ApplicationRequest) (*domain.ApplicationJuridical, error) {
	u, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	if u.Type != domain.UserTypePhysical {
		return nil, errors.New("Подать заявку могут только физические лица")
	}

	hasActive, err := s.appRepo.HasActiveApplicationByUser(userID)
	if err != nil {
		return nil, err
	}
	if hasActive {
		return nil, errors.New("У вас уже есть заявка на рассмотрении")
	}

	plan := domain.AppPlan(strings.TrimSpace(req.Plan))
	if plan == "" {
		plan = domain.AppPlanPaid
	}
	payerName := strings.TrimSpace(req.PayerName)
	if plan == domain.AppPlanTrial {
		existingSub, err := s.subscriptionRepo.GetByUserID(userID)
		if err != nil {
			return nil, err
		}
		if existingSub != nil {
			return nil, httpx.ErrBadRequest("Пробный период доступен только тем, кто ещё не оформлял подписку")
		}
	}
	if plan == domain.AppPlanPaid && payerName == "" {
		return nil, httpx.ErrBadRequest("Укажите ФИО плательщика")
	}

	// Способ оформления определяет начальный статус заявки: пробный период уходит
	// на проверку данных, оплата по QR — сразу на проверку оплаты (данные и оплату
	// администратор проверяет одним действием).
	initialStatus := domain.AppStatusPendingReview
	if plan == domain.AppPlanPaid {
		initialStatus = domain.AppStatusPaymentPending
	}

	emailTrim := strings.TrimSpace(req.Email)
	if emailTrim != "" {
		existing, _ := s.repo.GetByEmail(emailTrim)
		if existing != nil && existing.ID != userID {
			return nil, httpx.ErrBadRequest("email уже занят")
		}
	}

	nextCC := u.CountryCode
	nextCity := u.City
	if strings.TrimSpace(req.CountryCode) != "" {
		nextCC = strings.TrimSpace(req.CountryCode)
	}
	if strings.TrimSpace(req.City) != "" {
		nextCity = strings.TrimSpace(req.City)
	}
	if strings.TrimSpace(req.CountryCode) != "" || strings.TrimSpace(req.City) != "" {
		if !s.geoService.IsValid(nextCC, nextCity) {
			return nil, httpx.ErrBadRequest("недопустимая пара страна/город")
		}
	}

	updates := map[string]interface{}{}
	if strings.TrimSpace(req.MiddleName) != "" {
		updates["middle_name"] = strings.TrimSpace(req.MiddleName)
	}
	if emailTrim != "" {
		updates["email"] = emailTrim
	}
	if strings.TrimSpace(req.City) != "" {
		updates["city"] = strings.TrimSpace(req.City)
	}
	if strings.TrimSpace(req.CountryCode) != "" {
		updates["country_code"] = strings.TrimSpace(req.CountryCode)
	}
	if strings.TrimSpace(req.Gender) != "" {
		updates["gender"] = domain.Gender(strings.TrimSpace(req.Gender))
	}
	if len(updates) > 0 {
		updates["updated_at"] = gorm.Expr("NOW()")
	}

	clubID := req.ClubID.Ptr()
	if clubID == nil {
		clubID = req.Club.Ptr()
	}
	if clubID != nil {
		if *clubID <= 0 {
			return nil, httpx.ErrBadRequest("укажите корректный клуб")
		}
		if _, err := s.clubRepo.GetByID(*clubID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, httpx.ErrBadRequest("клуб не найден")
			}
			return nil, err
		}
	}

	app := &domain.ApplicationJuridical{
		UserID:           userID,
		OrganizationName: req.OrganizationName,
		OrganizationCode: req.OrganizationCode,
		OrganizationType: req.OrganizationType,
		ClubID:           clubID,
		Status:           initialStatus,
		Plan:             plan,
		PayerName:        payerName,
	}

	err = s.repo.WithTx(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&domain.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return tx.Create(app).Error
	})
	if err != nil {
		return nil, err
	}

	return s.appRepo.GetByID(app.ID)
}

func (s *UserService) CancelMyJuridicalApplication(userID int64) error {
	err := s.appRepo.CancelPendingApplicationForUser(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrBadRequest("Нет заявки на рассмотрении")
		}
		return err
	}
	return nil
}

func (s *UserService) GetMyApplication(userID int64) (*user.MyApplicationResponse, error) {
	app, err := s.appRepo.GetLatestByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("application")
		}
		return nil, err
	}

	return &user.MyApplicationResponse{
		ID:               app.ID,
		Status:           string(app.Status),
		Plan:             string(app.Plan),
		OrganizationName: app.OrganizationName,
		OrganizationType: app.OrganizationType,
		OrganizationCode: app.OrganizationCode,
		PayerName:        app.PayerName,
		ClubID:           app.ClubID,
		AdminComment:     app.AdminComment,
		CreatedAt:        app.CreatedAt,
		UpdatedAt:        app.UpdatedAt,
	}, nil
}

func (s *UserService) GetMySubscription(userID int64) (*user.MySubscriptionResponse, error) {
	u, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	sub := s.resolveSubscription(u)
	app, _ := s.appRepo.GetLatestByUserID(userID)

	resp := &user.MySubscriptionResponse{
		CanPay:      false,
		PaymentFlow: "",
	}

	if app != nil {
		resp.ApplicationStatus = string(app.Status)
		resp.ApplicationPlan = string(app.Plan)
		resp.AdminComment = app.AdminComment
	}

	if sub != nil {
		now := time.Now()
		resp.Status = string(sub.Status)
		resp.IsActive = sub.IsActive(now)
		resp.TrialEndsAt = sub.TrialEndsAt
		resp.ExpiresAt = sub.ExpiresAt
		resp.OrganizationName = sub.OrganizationName
		resp.OrganizationType = sub.OrganizationType
		resp.OrganizationCode = sub.OrganizationCode
		if sub.ExpiresAt != nil {
			days := int(sub.ExpiresAt.Sub(now).Hours() / 24)
			if days < 0 {
				days = 0
			}
			resp.DaysLeft = &days
		}

		if sub.Status == domain.SubscriptionExpired {
			resp.CanPay = true
			resp.PaymentFlow = "renewal"
		} else if sub.Status == domain.SubscriptionTrialing && sub.IsActive(now) &&
			app != nil && app.Status == domain.AppStatusApproved {
			resp.CanPay = true
			resp.PaymentFlow = "upgrade"
		}
	} else if app != nil {
		switch app.Status {
		case domain.AppStatusAwaitingPayment, domain.AppStatusPaymentRejected:
			resp.CanPay = true
			resp.PaymentFlow = "initial"
		}
	}

	return resp, nil
}

func (s *UserService) MarkSubscriptionPaid(userID int64, payerName string) error {
	u, err := s.repo.GetByID(userID)
	if err != nil {
		return err
	}

	app, err := s.appRepo.GetLatestByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrBadRequest("нет заявки для оплаты")
		}
		return err
	}

	payer := strings.TrimSpace(payerName)
	if payer == "" {
		return httpx.ErrBadRequest("Укажите ФИО плательщика")
	}

	sub := s.resolveSubscription(u)

	switch {
	case app.Status == domain.AppStatusAwaitingPayment || app.Status == domain.AppStatusPaymentRejected:
		return s.markInitialPaymentPending(app.ID, payer)
	case app.Status == domain.AppStatusApproved && sub != nil &&
		(sub.Status == domain.SubscriptionExpired || sub.Status == domain.SubscriptionTrialing):
		return s.markRenewalPaymentPending(app.ID, payer)
	default:
		return httpx.ErrBadRequest("оплата сейчас недоступна")
	}
}

func (s *UserService) markInitialPaymentPending(appID int64, payerName string) error {
	return s.repo.WithTx(func(tx *gorm.DB) error {
		res := tx.Model(&domain.ApplicationJuridical{}).
			Where("id = ? AND status IN ?", appID, []domain.AppStatus{
				domain.AppStatusAwaitingPayment,
				domain.AppStatusPaymentRejected,
			}).
			Updates(map[string]interface{}{
				"status":     domain.AppStatusPaymentPending,
				"payer_name": payerName,
				"updated_at": gorm.Expr("NOW()"),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return httpx.ErrBadRequest("оплата сейчас недоступна")
		}
		return nil
	})
}

func (s *UserService) markRenewalPaymentPending(appID int64, payerName string) error {
	return s.repo.WithTx(func(tx *gorm.DB) error {
		res := tx.Model(&domain.ApplicationJuridical{}).
			Where("id = ? AND status = ?", appID, domain.AppStatusApproved).
			Updates(map[string]interface{}{
				"status":     domain.AppStatusPaymentPending,
				"payer_name": payerName,
				"updated_at": gorm.Expr("NOW()"),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return httpx.ErrBadRequest("оплата сейчас недоступна")
		}
		return nil
	})
}

func (s *UserService) SearchUsersByName(query string) ([]club.UserSearchItem, error) {
	users, err := s.repo.SearchUsersByName(query, 20)
	if err != nil {
		return nil, err
	}
	return mapper.ToUserSearchItems(users), nil
}

func requireActiveOrganizerSubscription(repo *repository.SubscriptionRepository, userID int64) error {
	if repo == nil {
		return httpx.ErrBadRequest("Нужна активная подписка организатора")
	}
	sub, err := repo.GetByUserID(userID)
	if err != nil {
		return err
	}
	if sub == nil || !sub.IsActive(time.Now()) {
		return httpx.ErrBadRequest("Нужна активная подписка организатора")
	}
	return nil
}
