package service

import (
	"errors"
	"time"

	"billiard-server/config"
	"billiard-server/internal/auth"
	"billiard-server/internal/auth/jwt"
	domain_dto "billiard-server/internal/domain/dto/user"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
	jwt  *jwt.Manager
	cfg  *config.Config
}

func NewUserService(r *repository.UserRepository, jwtManager *jwt.Manager, cfg *config.Config) *UserService {
	return &UserService{
		repo: r,
		jwt:  jwtManager,
		cfg:  cfg,
	}
}

func (s *UserService) Register(req user.RegisterRequest) (user.UserProfileResponse, error) {
	existing, _ := s.repo.GetByEmail(req.Email)
	if existing != nil && existing.ID != 0 {
		return user.UserProfileResponse{}, errors.New("email already exists")
	}

	existingPhone, _ := s.repo.GetByPhone(req.Phone)
	if existingPhone != nil && existingPhone.ID != 0 {
		return user.UserProfileResponse{}, errors.New("phone already exists")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	userModel := mapper.ToUserModel(req, hash, time.Now())

	if err := s.repo.Create(userModel); err != nil {
		return user.UserProfileResponse{}, err
	}

	return mapper.ToUserProfile(userModel), nil
}

func (s *UserService) Login(req user.LoginRequest) (string, string, user.UserProfileResponse, error) {
	u, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return "", "", user.UserProfileResponse{}, errors.New("invalid credentials")
	}

	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		return "", "", user.UserProfileResponse{}, errors.New("invalid credentials")
	}

	access, _ := s.jwt.GenerateAccess(u.ID, s.cfg.AccessTTL)
	refresh, _ := s.jwt.GenerateRefresh(u.ID, s.cfg.RefreshTTL)

	return access, refresh, mapper.ToUserProfile(u), nil
}

func (s *UserService) GetByID(id int64) (user.UserProfileResponse, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	return mapper.ToUserProfile(u), nil
}

func (s *UserService) Update(id int64, req user.UserUpdateRequest) (user.UserProfileResponse, error) {

	patch := domain_dto.UserUpdatePatch{
		FirstName:  &req.FirstName,
		LastName:   &req.LastName,
		MiddleName: &req.MiddleName,
		PhotoURL:   req.PhotoURL,
		BirthDate:  req.BirthDate,
		Email:      &req.Email,
		Phone:      &req.Phone,
		Gender:     &req.Gender,
		Country:    &req.Country,
		City:       &req.City,
	}

	u, err := s.repo.Update(id, patch)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	return mapper.ToUserProfile(&u), nil
}
