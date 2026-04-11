package service

import (
	"errors"

	"billiard-server/internal/auth"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
	"billiard-server/internal/timeutil"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(r repository.UserRepository) *UserService {
	return &UserService{repo: r}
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

	birthDate := timeutil.ParseBirthDate(req.BirthDate)

	userModel := mapper.ToUserModel(req, hash, birthDate)

	if err := s.repo.Create(userModel); err != nil {
		return user.UserProfileResponse{}, err
	}

	return mapper.ToUserProfile(userModel), nil
}

func (s *UserService) Login(req user.LoginRequest) (user.UserProfileResponse, error) {
	u, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return user.UserProfileResponse{}, errors.New("invalid credentials")
	}

	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		return user.UserProfileResponse{}, errors.New("invalid credentials")
	}

	return mapper.ToUserProfile(u), nil
}

func (s *UserService) GetTop() ([]user.UserTopResponse, error) {
	users, err := s.repo.GetTopByRating()
	if err != nil {
		return nil, err
	}

	result := make([]user.UserTopResponse, 0, len(users))

	for i := range users {
		result = append(result, mapper.ToUserTop(&users[i]))
	}

	return result, nil
}

func (s *UserService) GetByID(id int64) (user.UserProfileResponse, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return user.UserProfileResponse{}, err
	}

	return mapper.ToUserProfile(u), nil
}
