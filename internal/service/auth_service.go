package service

import (
	"errors"
	"time"

	"billiard-server/config"
	"billiard-server/internal/auth"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/domain"
	auth_dto "billiard-server/internal/dto/auth"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/geo"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
)

type AuthService struct {
	repo        *repository.UserRepository
	userService *UserService
	geo         *geo.GeoService
	jwt         *jwt.Manager
	cfg         *config.Config
}

func NewAuthService(r *repository.UserRepository, userService *UserService, geo *geo.GeoService, jwtManager *jwt.Manager, cfg *config.Config) *AuthService {
	return &AuthService{
		repo:        r,
		jwt:         jwtManager,
		userService: userService,
		geo:         geo,
		cfg:         cfg,
	}
}

func (s *AuthService) Register(req auth_dto.RegisterRequest) (user.UserProfileResponse, error) {
	// 1. Валидация для юр. лиц
	if req.UserType == string(domain.UserTypeJuridical) {
		if req.Email == "" { return user.UserProfileResponse{}, errors.New("email is required for juridical users") }
		if req.MiddleName == "" { return user.UserProfileResponse{}, errors.New("middle name is required") }
		if req.OrganizationName == "" { return user.UserProfileResponse{}, errors.New("organization name is required") }
		if req.OrganizationCode == "" { return user.UserProfileResponse{}, errors.New("organization code is required") }
		if req.OrganizationType == "" { return user.UserProfileResponse{}, errors.New("organization type is required") }
	}

	// 2. Проверка гео
	if !s.geo.IsValid(req.CountryCode, req.City) {
		return user.UserProfileResponse{}, errors.New("location is not valid")
	}

	// 3. Проверка уникальности
	if req.Email != "" {
		if u, _ := s.repo.GetByEmail(req.Email); u != nil {
			return user.UserProfileResponse{}, errors.New("email already exists")
		}
	}
	
	if u, _ := s.repo.GetByPhone(req.Phone); u != nil {
		return user.UserProfileResponse{}, errors.New("phone already exists")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return user.UserProfileResponse{}, err
	}
	
	var profile user.UserProfileResponse

	// 4. Единая транзакция регистрации
	err = s.repo.Transaction(func(txRepo *repository.UserRepository) error {
		// Всегда регистрируем как Physical (физлицо) изначально
		initialType := domain.UserTypePhysical
		now := time.Now()
		
		// Маппим запрос в модель
		userModel := mapper.ToUserModel(req, hash, now, initialType)

		// Нам нужен объект gorm.DB из репозитория для методов Create, InitStats и InitSettings
		tx := txRepo.GetDB()

		// Создаем пользователя
		created, err := txRepo.Create(tx, userModel)
		if err != nil {
			return err
		}

		// Инициализируем статистику и настройки (как это делает UserService)
		if err := txRepo.InitStats(tx, created.ID); err != nil {
			return err
		}
		if err := txRepo.InitSettings(tx, created.ID); err != nil {
			return err
		}

		// Если это была заявка на юр. лицо — создаем запись в таблице заявок
		if req.UserType == string(domain.UserTypeJuridical) {
			application := &domain.ApplicationJuridical{
				UserID:           created.ID,
				OrganizationName: req.OrganizationName,
				OrganizationType: req.OrganizationType,
				OrganizationCode: req.OrganizationCode,
				ClubID:           req.ClubID,
				Status:           domain.AppStatusPending,
			}
			if err := txRepo.CreateApplication(application); err != nil {
				return err
			}
		}

		// Маппим результат в профиль для ответа
		countryName := s.geo.GetCountryName(created.CountryCode)
		profile = mapper.ToUserProfile(*created, countryName)
		
		return nil
	})
	
	return profile, err
}

func (s *AuthService) Login(req auth_dto.LoginRequest) (string, string, user.UserProfileResponse, error) {
	u, err := s.repo.GetByPhone(req.Phone)
	if err != nil || u == nil {
		return "", "", user.UserProfileResponse{}, errors.New("invalid credentials")
	}

	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		return "", "", user.UserProfileResponse{}, errors.New("invalid credentials")
	}

	access, _ := s.jwt.GenerateAccess(u.ID, string(u.Role), s.cfg.AccessTTL)
	refresh, _ := s.jwt.GenerateRefresh(u.ID, string(u.Role), s.cfg.RefreshTTL)

	var countryName = s.geo.GetCountryName(u.CountryCode)

	return access, refresh, mapper.ToUserProfile(*u, countryName), nil
}

func (s *AuthService) ChangePassword(userID int64, req auth_dto.ChangePasswordRequest) error {
	u, err := s.repo.GetByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	if !auth.CheckPassword(u.PasswordHash, req.OldPassword) {
		return errors.New("invalid old password")
	}

	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	return s.repo.Update(userID, map[string]interface{}{
		"password_hash": hash,
	})
}

func (s *AuthService) AdminLogin(email, password string) (string, error) {
	user, err := s.repo.GetByEmail(email)
	if err != nil || user == nil {
		return "", errors.New("invalid credentials")
	}
	if user.Role != domain.RoleAdmin {
		return "", errors.New("forbidden")
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		return "", errors.New("invalid credentials")
	}
	return s.jwt.Generate(user.ID, string(user.Role), s.cfg.AccessTTL)
}