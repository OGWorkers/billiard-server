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
	"billiard-server/internal/repository"
	"errors"
	"time"

	"gorm.io/gorm"
)

type UserService struct {
	repo            *repository.UserRepository
	appRepo         *repository.ApplicationRepository
	geoService      *geo.GeoService
	playerStatsRepo *repository.PlayerStatsRepository
}

func NewUserService(
	r *repository.UserRepository,
	appRepo *repository.ApplicationRepository,
	geo *geo.GeoService,
	playerStats *repository.PlayerStatsRepository,
) *UserService {
	return &UserService{
		repo:            r,
		appRepo:         appRepo,
		geoService:      geo,
		playerStatsRepo: playerStats,
	}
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

	resp := mapper.ToUserProfile(*u, countryName, recent)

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
		return nil, errors.New("only physical users can apply")
	}

	hasPending, err := s.appRepo.HasPendingByUser(userID)
	if err != nil {
		return nil, err
	}
	if hasPending {
		return nil, errors.New("pending application already exists")
	}

	app := &domain.ApplicationJuridical{
		UserID:           userID,
		OrganizationName: req.OrganizationName,
		OrganizationCode: req.OrganizationCode,
		OrganizationType: req.OrganizationType,
		ClubID:           req.ClubID,
		Status:           domain.AppStatusPending,
	}

	if err := s.appRepo.Create(app); err != nil {
		return nil, err
	}

	return app, nil
}

func (s *UserService) SearchJuridicalUsers(query string) ([]club.JuridicalUserSearchItem, error) {
	users, err := s.repo.SearchJuridicalUsers(query, 20)
	if err != nil {
		return nil, err
	}
	return mapper.ToJuridicalSearchItems(users), nil
}
