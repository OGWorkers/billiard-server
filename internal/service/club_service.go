package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/mapper"
	"billiard-server/internal/repository"
	"errors"
	"time"
)

type ClubService struct {
	repo *repository.ClubRepository
}

func NewClubService(r *repository.ClubRepository) *ClubService {
	return &ClubService{repo: r}
}

func (s *ClubService) CreateClub(club *club.CreateClubRequest, creatorId int64) (*domain.Club, error) {
	existing, err := s.repo.GetByName(club.Name)
	if err != nil {
		return nil, err
	}

	if existing != nil && existing.ID != 0 {
		return nil, errors.New("club already exists")
	}

	clubModel := mapper.ToClubModel(*club, creatorId, time.Now())

	created, err := s.repo.Create(clubModel)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *ClubService) GetAll(clubID *int64) ([]club.ClubListResponse, error) {

	clubs, err := s.repo.GetAll(clubID)
	if err != nil {
		return nil, err
	}

	result := make([]club.ClubListResponse, 0, len(clubs))

	for i := range clubs {
		result = append(result, mapper.ToClubList(&clubs[i]))
	}

	return result, nil
}

func (s *ClubService) GetByID(id int64) (club.ClubResponse, error) {
	t, err := s.repo.GetByID(id)
	if err != nil {
		return club.ClubResponse{}, err
	}

	return mapper.ToClubResponse(t), nil
}
