package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"errors"
	"time"

	"gorm.io/gorm"
)

type ClubService struct {
	repo *repository.ClubRepository
}

func NewClubService(r *repository.ClubRepository) *ClubService {
	return &ClubService{repo: r}
}

func (s *ClubService) CreateClub(club *club.CreateClubRequest, creatorId int64) (*club.ClubResponse, error) {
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

	response := mapper.ToClubResponse(created)

	return &response, nil
}

func (s *ClubService) GetAll(managerID *int64, country, city *string) ([]club.ClubListResponse, error) {

	clubs, err := s.repo.GetAll(managerID, country, city)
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

func (s *ClubService) Update(id int64, userID int64, req club.UpdateClubRequest) (*club.ClubResponse, error) {
	club, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !isClubManager(club, userID) {
		return nil, httpx.ErrForbidden()
	}

	updates := map[string]interface{}{}

	if req.Name != nil {
		updates["name"] = *req.Name
	}

	if req.Description != nil {
		updates["description"] = *req.Description
	}

	if req.PhotoURL != nil {
		updates["photoUrl"] = *req.PhotoURL
	}

	if req.Country != nil {
		updates["country"] = *req.Country
	}

	if req.City != nil {
		updates["city"] = *req.City
	}

	if req.Address != nil {
		updates["address"] = *req.Address
	}

	if req.Latitude != nil {
		updates["latitude"] = *req.Latitude
	}
	if req.Longitude != nil {
		updates["longitude"] = *req.Longitude
	}

	if req.TablesCount != nil {
		updates["tables_count"] = *req.TablesCount
	}

	if req.ContactPhone != nil {
		updates["contact_phone"] = *req.ContactPhone
	}

	updates["updated_at"] = gorm.Expr("NOW()")

	if len(updates) == 0 {
		return nil, errors.New("nothing to update")
	}

	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	updatedClub, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	return &updatedClub, nil
}

func (s *ClubService) Delete(id int64, userID int64) error {
	club, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if !isClubManager(club, userID) {
		return httpx.ErrForbidden()
	}

	return s.repo.Delete(id)
}

func (s *ClubService) AddManager(id int64, userID int64, addManagerUserId int64) error {
	club, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if !isClubManager(club, userID) {
		return httpx.ErrForbidden()
	}

	return s.repo.AddManager(id, addManagerUserId)
}

func (s *ClubService) RemoveManager(id int64, userID int64, addManagerUserId int64) error {
	club, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if !isClubManager(club, userID) {
		return httpx.ErrForbidden()
	}

	return s.repo.RemoveManager(id, addManagerUserId)
}

func isClubManager(club *domain.Club, userID int64) bool {
	for _, m := range club.Managers {
		if m.ID == userID {
			return true
		}
	}
	return false
}
