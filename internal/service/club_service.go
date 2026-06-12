package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/club"
	"billiard-server/internal/geo"
	"billiard-server/internal/geocoding"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/pkg/slug"
	"billiard-server/internal/repository"

	"gorm.io/gorm"
)

type ClubService struct {
	repo       *repository.ClubRepository
	branchRepo *repository.ClubBranchRepository
	geo        *geocoding.Client
	geoService *geo.GeoService
}

func NewClubService(r *repository.ClubRepository, br *repository.ClubBranchRepository, geoClient *geocoding.Client, geoService *geo.GeoService) *ClubService {
	return &ClubService{repo: r, branchRepo: br, geo: geoClient, geoService: geoService}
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

	countryCode := strings.TrimSpace(req.CountryCode)
	city := strings.TrimSpace(req.City)

	if !s.geoService.IsValid(countryCode, city) {
		return nil, httpx.ErrBadRequest("Указано некорректное местоположение")
	}
	country := s.geoService.GetCountryName(countryCode)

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
	clubModel := mapper.ToClubModel(*req, creatorID, now, latPtr, lngPtr, country)

	clubModel.Slug, err = slug.EnsureUnique(clubModel.Name, s.repo.IsSlugTaken)
	if err != nil {
		return nil, err
	}

	extras := make([]struct {
		city, address string
		contact       *string
		lat, lng      *float64
	}, 0, len(req.Branches))
	for _, extra := range req.Branches {
		ci := strings.TrimSpace(extra.City)
		ad := strings.TrimSpace(extra.Address)
		if ci == "" || ad == "" {
			return nil, httpx.ErrBadRequest("у каждого дополнительного филиала должны быть город и адрес")
		}
		if strings.EqualFold(ci, city) && strings.EqualFold(ad, address) {
			return nil, httpx.ErrBadRequest("дополнительный филиал совпадает с главным по городу и адресу")
		}
		elat, elng, err := s.resolveBranchCoords(ctx, country, ci, ad, extra.Latitude, extra.Longitude)
		if err != nil {
			return nil, err
		}
		extras = append(extras, struct {
			city, address string
			contact       *string
			lat, lng      *float64
		}{city: ci, address: ad, contact: extra.ContactPhone, lat: elat, lng: elng})
	}

	err = s.branchRepo.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(clubModel).Error; err != nil {
			return err
		}
		br := &domain.ClubBranch{
			ClubID:       clubModel.ID,
			IsPrimary:    true,
			City:         city,
			Address:      address,
			ContactPhone: req.ContactPhone,
			Latitude:     latPtr,
			Longitude:    lngPtr,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := tx.Create(br).Error; err != nil {
			return err
		}
		for _, ex := range extras {
			extraBr := &domain.ClubBranch{
				ClubID:       clubModel.ID,
				IsPrimary:    false,
				City:         ex.city,
				Address:      ex.address,
				ContactPhone: ex.contact,
				Latitude:     ex.lat,
				Longitude:    ex.lng,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			if err := tx.Create(extraBr).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	created, err := s.repo.GetByID(clubModel.ID)
	if err != nil {
		return nil, err
	}

	response := mapper.ToClubResponse(created)
	return &response, nil
}

func (s *ClubService) GetMapMarkers() ([]club.MapMarker, error) {
	branches, err := s.branchRepo.ListWithCoordinatesForMap()
	if err != nil {
		return nil, err
	}
	out := make([]club.MapMarker, 0, len(branches))
	for i := range branches {
		b := &branches[i]
		if b.Latitude == nil || b.Longitude == nil || b.Club.ID == 0 {
			continue
		}
		phone := contactPhoneFromBranchOrClub(b.ContactPhone, b.Club.ContactPhone)
		out = append(out, club.MapMarker{
			ID:           b.ID,
			ClubID:       b.ClubID,
			ClubSlug:     b.Club.Slug,
			ClubName:     b.Club.Name,
			City:         b.City,
			Address:      b.Address,
			ContactPhone: phone,
			Latitude:     *b.Latitude,
			Longitude:    *b.Longitude,
		})
	}
	return out, nil
}

func (s *ClubService) ListCatalog(q club.ClubCatalogQuery) (*club.ClubListPage, error) {
	page, limit := q.Page, q.Limit
	if limit <= 0 {
		limit = repository.ClubCatalogDefaultLimit
	}
	if limit > repository.ClubCatalogMaxLimit {
		limit = repository.ClubCatalogMaxLimit
	}
	if page <= 0 {
		page = 1
	}
	f := repository.ClubCatalogFilters{
		ManagerID:  q.ManagerID,
		Country:    q.Country,
		City:       q.City,
		Q:          q.Q,
		Page:       page,
		Limit:      limit,
		ByActivity: q.ByActivity,
	}
	rows, total, err := s.repo.ListCatalog(f)
	if err != nil {
		return nil, err
	}
	items := make([]club.ClubListItem, 0, len(rows))
	for i := range rows {
		items = append(items, catalogRowToListItem(&rows[i]))
	}
	return &club.ClubListPage{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func contactPhoneFromBranchOrClub(branch, club *string) *string {
	if branch != nil && strings.TrimSpace(*branch) != "" {
		return branch
	}
	return club
}

func catalogRowToListItem(row *repository.ClubCatalogRow) club.ClubListItem {
	var photo *string
	if row.PhotoURL.Valid {
		s := row.PhotoURL.String
		photo = &s
	}
	var lat, lng *float64
	if row.DisplayLat.Valid {
		v := row.DisplayLat.Float64
		lat = &v
	}
	if row.DisplayLng.Valid {
		v := row.DisplayLng.Float64
		lng = &v
	}
	dc, da := "", ""
	if row.DisplayCity.Valid {
		dc = row.DisplayCity.String
	}
	if row.DisplayAddress.Valid {
		da = row.DisplayAddress.String
	}
	phone := contactPhoneFromBranchOrSQLNull(row.BranchContact, row.ClubContact)
	return club.ClubListItem{
		ID:             row.ID,
		Slug:           row.Slug,
		Name:           row.Name,
		Description:    row.Description,
		PhotoURL:       photo,
		Country:        row.Country,
		BranchCount:    row.BranchCount,
		DisplayCity:    dc,
		DisplayAddress: da,
		Latitude:       lat,
		Longitude:      lng,
		ContactPhone:   phone,
	}
}

func contactPhoneFromBranchOrSQLNull(branch, club sql.NullString) *string {
	if branch.Valid && strings.TrimSpace(branch.String) != "" {
		s := strings.TrimSpace(branch.String)
		return &s
	}
	if club.Valid && strings.TrimSpace(club.String) != "" {
		s := strings.TrimSpace(club.String)
		return &s
	}
	return nil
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

	mergedCity := row.City
	if req.City != nil {
		mergedCity = strings.TrimSpace(*req.City)
	}
	mergedAddress := row.Address
	if req.Address != nil {
		mergedAddress = strings.TrimSpace(*req.Address)
	}
	mergedCountry := row.Country
	if req.CountryCode != nil {
		cc := strings.TrimSpace(*req.CountryCode)
		if !s.geoService.IsValid(cc, mergedCity) {
			return nil, httpx.ErrBadRequest("Указано некорректное местоположение")
		}
		mergedCountry = s.geoService.GetCountryName(cc)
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
		if req.CountryCode != nil {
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

	if req.ContactPhone != nil {
		updates["contact_phone"] = *req.ContactPhone
	}

	if len(updates) == 0 {
		return nil, httpx.ErrBadRequest("Нет данных для обновления")
	}

	updates["updated_at"] = gorm.Expr("NOW()")

	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	if err := s.syncPrimaryBranchFromClubRow(id); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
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

func (s *ClubService) ListBranches(clubID int64) ([]club.BranchResponse, error) {
	if _, err := s.repo.GetByID(clubID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("club")
		}
		return nil, err
	}
	rows, err := s.branchRepo.ListByClubID(clubID)
	if err != nil {
		return nil, err
	}
	out := make([]club.BranchResponse, 0, len(rows))
	for i := range rows {
		out = append(out, mapper.ToBranchResponse(&rows[i]))
	}
	return out, nil
}

func (s *ClubService) CreateBranch(clubID int64, userID int64, req *club.CreateBranchRequest) (*club.BranchResponse, error) {
	ctx := context.Background()

	clubRow, err := s.repo.GetByID(clubID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("club")
		}
		return nil, err
	}
	if !isClubManager(clubRow, userID) {
		return nil, httpx.ErrForbidden()
	}

	city := strings.TrimSpace(req.City)
	address := strings.TrimSpace(req.Address)

	latPtr, lngPtr, err := s.resolveBranchCoords(ctx, clubRow.Country, city, address, req.Latitude, req.Longitude)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	br := &domain.ClubBranch{
		ClubID:       clubID,
		IsPrimary:    false,
		City:         city,
		Address:      address,
		ContactPhone: req.ContactPhone,
		Latitude:     latPtr,
		Longitude:    lngPtr,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	created, err := s.branchRepo.Create(br)
	if err != nil {
		return nil, err
	}
	res := mapper.ToBranchResponse(created)
	return &res, nil
}

func (s *ClubService) UpdateBranch(branchID int64, userID int64, req club.UpdateBranchRequest) (*club.BranchResponse, error) {
	ctx := context.Background()

	b, err := s.branchRepo.GetByID(branchID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("branch")
		}
		return nil, err
	}
	clubRow, err := s.repo.GetByID(b.ClubID)
	if err != nil {
		return nil, err
	}
	if !isClubManager(clubRow, userID) {
		return nil, httpx.ErrForbidden()
	}

	mergedCity := b.City
	if req.City != nil {
		mergedCity = strings.TrimSpace(*req.City)
	}
	mergedAddress := b.Address
	if req.Address != nil {
		mergedAddress = strings.TrimSpace(*req.Address)
	}

	locChanged := req.City != nil || req.Address != nil

	manualBoth := req.Latitude != nil && req.Longitude != nil
	if (req.Latitude != nil) != (req.Longitude != nil) {
		return nil, httpx.ErrBadRequest("укажите и широту, и долготу")
	}

	updates := map[string]interface{}{}

	if locChanged {
		q := geocoding.ComposeQuery(clubRow.Country, mergedCity, mergedAddress)
		lat, lng, err := s.geo.Geocode(ctx, q)
		if err != nil {
			return nil, geocoding.MapToAppError(err)
		}
		updates["latitude"] = lat
		updates["longitude"] = lng
		updates["city"] = mergedCity
		updates["address"] = mergedAddress
	} else {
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

	if req.ContactPhone != nil {
		updates["contact_phone"] = *req.ContactPhone
	}

	if len(updates) == 0 {
		return nil, httpx.ErrBadRequest("Нет данных для обновления")
	}

	updates["updated_at"] = gorm.Expr("NOW()")

	if err := s.branchRepo.Update(branchID, updates); err != nil {
		return nil, err
	}

	fresh, err := s.branchRepo.GetByID(branchID)
	if err != nil {
		return nil, err
	}

	if fresh.IsPrimary {
		if err := s.syncClubRowFromPrimaryBranch(fresh); err != nil {
			return nil, err
		}
	}

	res := mapper.ToBranchResponse(fresh)
	return &res, nil
}

func (s *ClubService) DeleteBranch(branchID int64, userID int64) error {
	b, err := s.branchRepo.GetByID(branchID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.ErrNotFound("branch")
		}
		return err
	}
	clubRow, err := s.repo.GetByID(b.ClubID)
	if err != nil {
		return err
	}
	if !isClubManager(clubRow, userID) {
		return httpx.ErrForbidden()
	}

	n, err := s.branchRepo.CountByClubID(b.ClubID)
	if err != nil {
		return err
	}
	if n <= 1 {
		return httpx.ErrBadRequest("нельзя удалить единственный филиал клуба")
	}

	tn, err := s.branchRepo.CountTournamentsByBranchID(branchID)
	if err != nil {
		return err
	}
	if tn > 0 {
		return httpx.ErrBadRequest("нельзя удалить филиал, на котором есть турниры")
	}

	if b.IsPrimary {
		rows, err := s.branchRepo.ListByClubID(b.ClubID)
		if err != nil {
			return err
		}
		var replacement *domain.ClubBranch
		for i := range rows {
			if rows[i].ID != branchID {
				replacement = &rows[i]
				break
			}
		}
		if replacement == nil {
			return httpx.ErrBadRequest("не удалось выбрать новый основной филиал")
		}
		if err := s.branchRepo.SetPrimary(replacement.ID, b.ClubID); err != nil {
			return err
		}
		ref, err := s.branchRepo.GetByID(replacement.ID)
		if err != nil {
			return err
		}
		if err := s.syncClubRowFromPrimaryBranch(ref); err != nil {
			return err
		}
	}

	return s.branchRepo.Delete(branchID)
}

func (s *ClubService) syncPrimaryBranchFromClubRow(clubID int64) error {
	c, err := s.repo.GetByID(clubID)
	if err != nil {
		return err
	}
	primary, err := s.branchRepo.GetPrimaryByClubID(clubID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	return s.branchRepo.Update(primary.ID, map[string]interface{}{
		"city":          c.City,
		"address":       c.Address,
		"contact_phone": c.ContactPhone,
		"latitude":      c.Latitude,
		"longitude":     c.Longitude,
		"updated_at":    gorm.Expr("NOW()"),
	})
}

func (s *ClubService) syncClubRowFromPrimaryBranch(b *domain.ClubBranch) error {
	return s.repo.Update(b.ClubID, map[string]interface{}{
		"city":          b.City,
		"address":       b.Address,
		"contact_phone": b.ContactPhone,
		"latitude":      b.Latitude,
		"longitude":     b.Longitude,
		"updated_at":    gorm.Expr("NOW()"),
	})
}

func isClubManager(club *domain.Club, userID int64) bool {
	for _, m := range club.Managers {
		if m.ID == userID {
			return true
		}
	}
	return false
}

func (s *ClubService) resolveBranchCoords(ctx context.Context, country, city, address string, reqLat, reqLng *float64) (*float64, *float64, error) {
	if reqLat != nil && reqLng != nil {
		if err := geocoding.ValidatePair(*reqLat, *reqLng); err != nil {
			return nil, nil, httpx.ErrBadRequest("некорректные координаты")
		}
		la := *reqLat
		lo := *reqLng
		return &la, &lo, nil
	}
	if reqLat != nil || reqLng != nil {
		return nil, nil, httpx.ErrBadRequest("укажите и широту, и долготу, либо не задавайте координаты вручную")
	}
	lat, lng, err := s.geo.Geocode(ctx, geocoding.ComposeQuery(country, city, address))
	if err != nil {
		return nil, nil, geocoding.MapToAppError(err)
	}
	return &lat, &lng, nil
}
