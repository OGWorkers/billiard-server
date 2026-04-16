package service

import (
	"errors"
	"time"

	"billiard-server/config"
	"billiard-server/internal/auth"
	"billiard-server/internal/auth/jwt"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
)

type AuthService struct {
	repo *repository.UserRepository
	jwt  *jwt.Manager
	cfg  *config.Config
}

func NewAuthService(r *repository.UserRepository, jwtManager *jwt.Manager, cfg *config.Config) *AuthService {
	return &AuthService{
		repo: r,
		jwt:  jwtManager,
		cfg:  cfg,
	}
}

func (s *AuthService) Register(req user.RegisterRequest) (user.UserProfileResponse, error) {
	if u, err := s.repo.GetByEmail(req.Email); err == nil && u != nil {
		return user.UserProfileResponse{}, errors.New("email already exists")
	}

	if u, err := s.repo.GetByPhone(req.Phone); err == nil && u != nil {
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

func (s *AuthService) Login(req user.LoginRequest) (string, string, user.UserProfileResponse, error) {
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
