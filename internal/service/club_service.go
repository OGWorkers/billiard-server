package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/geocoding"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/pkg/slug"
	"billiard-server/internal/repository"
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ClubService struct {
	repo *repository.ClubRepository
	geo  *geocoding.Client
}

func NewClubService(r *repository.ClubRepository, geo *geocoding.Client) *ClubService {
	return &ClubService{repo: r, geo: geo}
}

func locationPartsEqual(country, city, address, mergedCountry, mergedCity, mergedAddress string) bool {
	return strings.EqualFold(strings.TrimSpace(country), strings.TrimSpace(mergedCountry)) &&
		strings.EqualFold(strings.TrimSpace(city), strings.TrimSpace(mergedCity)) &&
		strings.EqualFold(strings.TrimSpace(address), strings.TrimSpace(mergedAddress))
}

func (s *ClubService) CreateClub(req *club.CreateClubRequest, creatorID int64) (*club.ClubResponse, error) {
	ctx := context.Background()

	name := strings.TrimSpace(req.Name)
	address := strings.TrimSpace(req.Address)

	dup, err := s.repo.ExistsSameNormalizedNameAndAddress(name, address)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, httpx.ErrBadRequest("клуб с таким названием и адресом уже существует")
	}

	country := strings.TrimSpace(req.Country)
	city := strings.TrimSpace(req.City)

	var latPtr, lngPtr *float64

	if req.Latitude != nil && req.Longitude != nil {
		if err := geocoding.ValidatePair(*req.Latitude, *req.Longitude); err != nil {
			return nil, httpx.ErrBadRequest("некорректные координаты")
		}
		la := *req.Latitude
		lo := *req.Longitude
		latPtr = &la
		lngPtr = &lo
	} else if req.Latitude != nil || req.Longitude != nil {
		return nil, httpx.ErrBadRequest("укажите и широту, и долготу, либо не задавайте координаты вручную")
	} else {
		q := geocoding.ComposeQuery(country, city, address)
		lat, lng, err := s.geo.Geocode(ctx, q)
		if err != nil {
			return nil, geocoding.MapToAppError(err)
		}
		latPtr = &lat
		lngPtr = &lng
	}

	now := time.Now()
	clubModel := mapper.ToClubModel(*req, creatorID, now, latPtr, lngPtr)

	clubModel.Slug, err = slug.EnsureUnique(clubModel.Name, s.repo.IsSlugTaken)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.Create(clubModel)
	if err != nil {
		return nil, err
	}

	response := mapper.ToClubResponse(created)
	return &response, nil
}

func (s *ClubService) GetMapMarkers() ([]club.MapMarker, error) {
	clubs, err := s.repo.ListWithCoordinates()
	if err != nil {
		return nil, err
	}
	out := make([]club.MapMarker, 0, len(clubs))
	for i := range clubs {
		c := &clubs[i]
		if c.Latitude == nil || c.Longitude == nil {
			continue
		}
		out = append(out, club.MapMarker{
			ID:        c.ID,
			Name:      c.Name,
			Latitude:  *c.Latitude,
			Longitude: *c.Longitude,
		})
	}
	return out, nil
}

func (s *ClubService) GetAll(managerID *int64, country, city *string, limit *int, byActivity bool) ([]club.ClubListResponse, error) {

	clubs, err := s.repo.GetAll(managerID, country, city, limit, byActivity)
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return club.ClubResponse{}, httpx.ErrNotFound("club")
		}
		return club.ClubResponse{}, err
	}

	return mapper.ToClubResponse(t), nil
}

func (s *ClubService) GetBySlug(slug string) (club.ClubResponse, error) {
	t, err := s.repo.GetBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return club.ClubResponse{}, httpx.ErrNotFound("club")
		}
		return club.ClubResponse{}, err
	}

	return mapper.ToClubResponse(t), nil
}

func (s *ClubService) Update(id int64, userID int64, req club.UpdateClubRequest) (*club.ClubResponse, error) {
	ctx := context.Background()

	row, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("club")
		}
		return nil, err
	}

	if !isClubManager(row, userID) {
		return nil, httpx.ErrForbidden()
	}

	mergedCountry := row.Country
	if req.Country != nil {
		mergedCountry = strings.TrimSpace(*req.Country)
	}
	mergedCity := row.City
	if req.City != nil {
		mergedCity = strings.TrimSpace(*req.City)
	}
	mergedAddress := row.Address
	if req.Address != nil {
		mergedAddress = strings.TrimSpace(*req.Address)
	}

	locChanged := !locationPartsEqual(row.Country, row.City, row.Address, mergedCountry, mergedCity, mergedAddress)

	manualBoth := req.Latitude != nil && req.Longitude != nil
	if (req.Latitude != nil) != (req.Longitude != nil) {
		return nil, httpx.ErrBadRequest("укажите и широту, и долготу")
	}

	updates := map[string]interface{}{}

	if locChanged {
		q := geocoding.ComposeQuery(mergedCountry, mergedCity, mergedAddress)
		lat, lng, err := s.geo.Geocode(ctx, q)
		if err != nil {
			return nil, geocoding.MapToAppError(err)
		}
		updates["latitude"] = lat
		updates["longitude"] = lng
		updates["country"] = mergedCountry
		updates["city"] = mergedCity
		updates["address"] = mergedAddress
	} else {
		if req.Country != nil {
			updates["country"] = mergedCountry
		}
		if req.City != nil {
			updates["city"] = mergedCity
		}
		if req.Address != nil {
			updates["address"] = mergedAddress
		}
		if manualBoth {
			if err := geocoding.ValidatePair(*req.Latitude, *req.Longitude); err != nil {
				return nil, httpx.ErrBadRequest("некорректные координаты")
			}
			updates["latitude"] = *req.Latitude
			updates["longitude"] = *req.Longitude
		}
	}

	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}

	if req.Description != nil {
		updates["description"] = *req.Description
	}

	if req.PhotoURL != nil {
		updates["photoUrl"] = *req.PhotoURL
	}

	if req.TablesCount != nil {
		updates["tables_count"] = *req.TablesCount
	}

	if req.ContactPhone != nil {
		updates["contact_phone"] = *req.ContactPhone
	}

	if len(updates) == 0 {
		return nil, httpx.ErrBadRequest("nothing to update")
	}

	updates["updated_at"] = gorm.Expr("NOW()")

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
	clubRow, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("club")
		}
		return err
	}

	if !isClubManager(clubRow, userID) {
		return httpx.ErrForbidden()
	}

	return s.repo.Delete(id)
}

func (s *ClubService) RemoveManager(id int64, userID int64, addManagerUserId int64) error {
	clubRow, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if !isClubManager(clubRow, userID) {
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
