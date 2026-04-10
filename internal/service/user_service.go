package service

import (
	"billiard-server/internal/auth"
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/user"
	"billiard-server/internal/timeutil"
	"errors"
)

type UserService struct {
	repo domain.UserRepository
}

func NewUserService(r domain.UserRepository) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) Register(req user.RegisterRequest) (*domain.User, error) {
	existing, _ := s.repo.GetByEmail(req.Email)
	if existing != nil && existing.ID != 0 {
		return nil, errors.New("email already exists")
	}

	existingPhone, _ := s.repo.GetByPhone(req.Phone)
	if existingPhone != nil && existingPhone.ID != 0 {
		return nil, errors.New("phone already exists")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	userModel := &domain.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		MiddleName:   req.MiddleName,
		BirthDate:    timeutil.ParseBirthDate(req.BirthDate),
		Email:        req.Email,
		Phone:        req.Phone,
		Gender:       domain.Gender(req.Gender),
		City:         req.City,
		PasswordHash: hash,
	}

	if err := s.repo.Create(userModel); err != nil {
		return nil, err
	}

	return userModel, nil
}

func (s *UserService) Login(req user.LoginRequest) (*domain.User, error) {
	u, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		return nil, errors.New("invalid credentials")
	}

	u.PasswordHash = ""

	return u, nil
}

func (s *UserService) GetAll() ([]domain.User, error) {
	return s.repo.GetAll()
}

func (s *UserService) GetByID(id int64) (*domain.User, error) {
	return s.repo.GetByID(id)
}
