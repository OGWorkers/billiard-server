package service

import (
	"errors"
	"strings"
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
	emailTrim := strings.TrimSpace(req.Email)

	// 1. Валидация для юр. лиц (email обязателен и проверяется форматом binding при непустом значении)
	if req.UserType == string(domain.UserTypeJuridical) {
		if emailTrim == "" {
			return user.UserProfileResponse{}, errors.New("Email обязателен для юридических лиц")
		}
		if req.MiddleName == "" { return user.UserProfileResponse{}, errors.New("Отчество обязательно") }
		if req.OrganizationName == "" { return user.UserProfileResponse{}, errors.New("Название организации обязательно") }
		if req.OrganizationCode == "" { return user.UserProfileResponse{}, errors.New("Код организации обязателен") }
		if req.OrganizationType == "" { return user.UserProfileResponse{}, errors.New("Тип организации обязателен") }
	}

	// 2. Проверка гео
	if !s.geo.IsValid(req.CountryCode, req.City) {
		return user.UserProfileResponse{}, errors.New("Указано некорректное местоположение")
	}

	// 3. Проверка уникальности email (только если указан — физлицам не обязателен)
	if emailTrim != "" {
		if u, _ := s.repo.GetByEmail(emailTrim); u != nil {
			return user.UserProfileResponse{}, errors.New("Email уже занят")
		}
	}
	
	if u, _ := s.repo.GetByPhone(req.Phone); u != nil {
		return user.UserProfileResponse{}, errors.New("Телефон уже занят")
	}

	clubIDPtr := req.ClubID.Ptr()
	if clubIDPtr == nil {
		clubIDPtr = req.Club.Ptr()
	}
	if clubIDPtr != nil {
		if *clubIDPtr <= 0 {
			return user.UserProfileResponse{}, errors.New("Некорректный идентификатор клуба")
		}
		var cnt int64
		if err := s.repo.GetDB().Model(&domain.Club{}).Where("id = ?", *clubIDPtr).Count(&cnt).Error; err != nil {
			return user.UserProfileResponse{}, err
		}
		if cnt == 0 {
			return user.UserProfileResponse{}, errors.New("Клуб не найден")
		}
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return user.UserProfileResponse{}, err
	}
	
	var newUserID int64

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

		newUserID = created.ID

		// Если это была заявка на юр. лицо — создаем запись в таблице заявок
		if req.UserType == string(domain.UserTypeJuridical) {
			application := &domain.ApplicationJuridical{
				UserID:           created.ID,
				OrganizationName: req.OrganizationName,
				OrganizationType: req.OrganizationType,
				OrganizationCode: req.OrganizationCode,
				ClubID:           clubIDPtr,
				Status:           domain.AppStatusPendingReview,
			}
			if err := txRepo.CreateApplication(application); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	return s.userService.GetByID(newUserID)
}

func (s *AuthService) Login(req auth_dto.LoginRequest) (string, string, user.UserProfileResponse, error) {
	u, err := s.repo.GetByPhone(req.Phone)
	if err != nil || u == nil {
		return "", "", user.UserProfileResponse{}, errors.New("Неверный логин или пароль")
	}

	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		return "", "", user.UserProfileResponse{}, errors.New("Неверный логин или пароль")
	}

	access, _ := s.jwt.GenerateAccess(u.ID, string(u.Role), string(u.Type), s.cfg.AccessTTL)
	refresh, _ := s.jwt.GenerateRefresh(u.ID, string(u.Role), string(u.Type), s.cfg.RefreshTTL)

	prof, err := s.userService.GetByID(u.ID)
	if err != nil {
		return "", "", user.UserProfileResponse{}, err
	}

	return access, refresh, prof, nil
}

func (s *AuthService) Refresh(refreshToken string) (string, string, error) {
	if refreshToken == "" {
		return "", "", errors.New("Отсутствует refresh-токен")
	}

	claims, err := s.jwt.Parse(refreshToken)
	if err != nil || claims == nil {
		return "", "", errors.New("Недействительный refresh-токен")
	}
	if claims.Type != "refresh" {
		return "", "", errors.New("Недействительный refresh-токен")
	}

	u, err := s.repo.GetByID(claims.UserID)
	if err != nil || u == nil {
		return "", "", errors.New("Недействительный refresh-токен")
	}

	access, err := s.jwt.GenerateAccess(u.ID, string(u.Role), string(u.Type), s.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, err := s.jwt.GenerateRefresh(u.ID, string(u.Role), string(u.Type), s.cfg.RefreshTTL)
	if err != nil {
		return "", "", err
	}

	return access, refresh, nil
}

func (s *AuthService) ChangePassword(userID int64, req auth_dto.ChangePasswordRequest) error {
	u, err := s.repo.GetByID(userID)
	if err != nil {
		return errors.New("Пользователь не найден")
	}

	if !auth.CheckPassword(u.PasswordHash, req.OldPassword) {
		return errors.New("Неверный текущий пароль")
	}

	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	return s.repo.Update(userID, map[string]interface{}{
		"password_hash": hash,
	})
}

func (s *AuthService) AdminLogin(email, password string) (string, string, error) {
	user, err := s.repo.GetByEmail(email)
	if err != nil || user == nil {
		return "", "", errors.New("Неверный логин или пароль")
	}
	if user.Role != domain.RoleAdmin {
		return "", "", errors.New("Недостаточно прав для выполнения этого действия")
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		return "", "", errors.New("Неверный логин или пароль")
	}
	access, err := s.jwt.GenerateAccess(user.ID, string(user.Role), string(user.Type), s.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, err := s.jwt.GenerateRefresh(user.ID, string(user.Role), string(user.Type), s.cfg.RefreshTTL)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}