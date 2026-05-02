package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/announcement"
	"time"
)

func ToAnnouncementModel(req announcement.CreateAnnouncementRequest, sellerID int64, createdAt time.Time) *domain.Announcement {
	a := &domain.Announcement{
		Title:         req.Title,
		Description:   req.Description,
		Price:         req.Price,
		PriceType:     domain.PriceType(req.PriceType),
		Currency:      req.Currency,
		Category:      domain.AnnouncementCategory(req.Category),
		Subcategory:   req.Subcategory,
		Status:        domain.AnnouncementStatusActive,
		CountryCode:   req.CountryCode,
		City:          req.City,
		Phone:         req.Phone,
		WhatsAppPhone: req.WhatsAppPhone,
		Condition:     domain.AnnouncementCondition(req.Condition),
		SellerID:      sellerID,
		CreatedAt:     createdAt,
		UpdatedAt:     createdAt,
	}

	if req.Characteristics != nil {
		a.AnnouncementCharacteristics = ToAnnouncementCharacteristics(*req.Characteristics)
	}

	return a
}

func ToAnnouncementResponse(a *domain.Announcement) announcement.AnnouncementResponse {
	images := make([]string, 0, len(a.Images))
	for _, img := range a.Images {
		images = append(images, img.URL)
	}

	return announcement.AnnouncementResponse{
		ID:              a.ID,
		Slug:            a.Slug,
		Title:           a.Title,
		Description:     a.Description,
		Price:           a.Price,
		PriceType:       string(a.PriceType),
		Currency:        a.Currency,
		Category:        string(a.Category),
		Subcategory:     a.Subcategory,
		Status:          string(a.Status),
		CountryCode:     a.CountryCode,
		City:            a.City,
		Phone:           a.Phone,
		WhatsAppPhone:   a.WhatsAppPhone,
		Condition:       string(a.Condition),
		Images:          images,
		Characteristics: ToCharacteristicsDTO(a.AnnouncementCharacteristics),
		Seller:          ToAnnouncementSeller(a.Seller),
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}

func ToAnnouncementListItem(a *domain.Announcement) announcement.AnnouncementListItem {
	var preview *string
	if len(a.Images) > 0 {
		url := a.Images[0].URL
		preview = &url
	}

	return announcement.AnnouncementListItem{
		ID:              a.ID,
		Slug:            a.Slug,
		Title:           a.Title,
		Description:     a.Description,
		Price:           a.Price,
		PriceType:       string(a.PriceType),
		Currency:        a.Currency,
		Category:        string(a.Category),
		Subcategory:     a.Subcategory,
		Status:          string(a.Status),
		CountryCode:     a.CountryCode,
		City:            a.City,
		PreviewImage:    preview,
		Condition:       string(a.Condition),
		Characteristics: ToCharacteristicsDTO(a.AnnouncementCharacteristics),
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}

func ToAnnouncementSeller(u domain.User) announcement.AnnouncementSellerDTO {
	return announcement.AnnouncementSellerDTO{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		PhotoURL:  u.PhotoURL,
	}
}

func ToCharacteristicsDTO(c domain.AnnouncementCharacteristics) announcement.CharacteristicsDTO {
	return announcement.CharacteristicsDTO{
		Experience:         c.Experience,
		Qualification:      c.Qualification,
		ActionType:         c.ActionType,
		BallDiameter:       c.BallDiameter,
		BallMaterial:       c.BallMaterial,
		BallNumbering:      c.BallNumbering,
		CueBallColor:       c.CueBallColor,
		TableManufacturer:  c.TableManufacturer,
		TableSize:          c.TableSize,
		TableMaterial:      c.TableMaterial,
		TableSlabThickness: c.TableSlabThickness,
		CueView:            c.CueView,
		CueTrimming:        c.CueTrimming,
		CueMaterial:        c.CueMaterial,
		CueComposition:     c.CueComposition,
		CueManufacturer:    c.CueManufacturer,
	}
}

func ToAnnouncementCharacteristics(d announcement.CharacteristicsDTO) domain.AnnouncementCharacteristics {
	return domain.AnnouncementCharacteristics{
		Experience:         d.Experience,
		Qualification:      d.Qualification,
		ActionType:         d.ActionType,
		BallDiameter:       d.BallDiameter,
		BallMaterial:       d.BallMaterial,
		BallNumbering:      d.BallNumbering,
		CueBallColor:       d.CueBallColor,
		TableManufacturer:  d.TableManufacturer,
		TableSize:          d.TableSize,
		TableMaterial:      d.TableMaterial,
		TableSlabThickness: d.TableSlabThickness,
		CueView:            d.CueView,
		CueTrimming:        d.CueTrimming,
		CueMaterial:        d.CueMaterial,
		CueComposition:     d.CueComposition,
		CueManufacturer:    d.CueManufacturer,
	}
}

func ApplyCharacteristicsUpdates(updates map[string]interface{}, d *announcement.CharacteristicsDTO) {
	if d == nil {
		return
	}

	if d.Experience != nil {
		updates["experience"] = *d.Experience
	}
	if d.Qualification != nil {
		updates["qualification"] = *d.Qualification
	}
	if d.ActionType != nil {
		updates["action_type"] = *d.ActionType
	}
	if d.BallDiameter != nil {
		updates["ball_diameter"] = *d.BallDiameter
	}
	if d.BallMaterial != nil {
		updates["ball_material"] = *d.BallMaterial
	}
	if d.BallNumbering != nil {
		updates["ball_numbering"] = *d.BallNumbering
	}
	if d.CueBallColor != nil {
		updates["cue_ball_color"] = *d.CueBallColor
	}
	if d.TableManufacturer != nil {
		updates["table_manufacturer"] = *d.TableManufacturer
	}
	if d.TableSize != nil {
		updates["table_size"] = *d.TableSize
	}
	if d.TableMaterial != nil {
		updates["table_material"] = *d.TableMaterial
	}
	if d.TableSlabThickness != nil {
		updates["table_slab_thickness"] = *d.TableSlabThickness
	}
	if d.CueView != nil {
		updates["cue_view"] = *d.CueView
	}
	if d.CueTrimming != nil {
		updates["cue_trimming"] = *d.CueTrimming
	}
	if d.CueMaterial != nil {
		updates["cue_material"] = *d.CueMaterial
	}
	if d.CueComposition != nil {
		updates["cue_composition"] = *d.CueComposition
	}
	if d.CueManufacturer != nil {
		updates["cue_manufacturer"] = *d.CueManufacturer
	}
}
