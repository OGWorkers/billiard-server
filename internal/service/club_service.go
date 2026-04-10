package service

import (
	"billiard-server/internal/domain"
	"errors"
)

type ClubService struct {
	repo domain.ClubRepository
}

func NewClubService(r domain.ClubRepository) *ClubService {
	return &ClubService{repo: r}
}

func (s *ClubService) CreateClub(club *domain.Club) (*domain.Club, error) {
	existing, err := s.repo.GetByName(club.Name)
	if err != nil {
		return nil, err
	}

	if existing != nil && existing.ID != 0 {
		return nil, errors.New("club already exists")
	}

	created, err := s.repo.Create(club)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *ClubService) GetAll() ([]domain.Club, error) {
	return s.repo.GetAll()
}

func (s *ClubService) GetByID(id int64) (*domain.Club, error) {
	return s.repo.GetByID(id)
}
