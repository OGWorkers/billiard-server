package mapper

import (
	"strings"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/announcement"
	"billiard-server/internal/pkg/contact"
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
		WhatsAppPhone: contact.NormalizeWhatsAppForStorage(req.Phone, req.WhatsAppPhone),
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

func apiResponseCategory(a *domain.Announcement) string {
	if a.Category == domain.AnnouncementCategoryEquipment {
		return announcement.APICategoryEquipment
	}
	if a.Category == domain.AnnouncementCategoryService {
		switch a.Subcategory {
		case domain.SubcategoryCoach:
			return announcement.APICategoryCoach
		case domain.SubcategoryMaster:
			return announcement.APICategoryMaster
		}
	}
	return string(a.Category)
}

func apiResponseSubcategory(a *domain.Announcement) string {
	if a.Category == domain.AnnouncementCategoryEquipment {
		return a.Subcategory
	}
	return ""
}

func listPricePtr(a *domain.Announcement) *float64 {
	if a.PriceType != domain.PriceTypeFixed {
		return nil
	}
	p := a.Price
	return &p
}

func strPtrMeaningful(p *string) bool {
	return p != nil && strings.TrimSpace(*p) != ""
}

func characteristicsForAPI(a *domain.Announcement) *announcement.CharacteristicsDTO {
	switch a.Category {
	case domain.AnnouncementCategoryService:
		return serviceCharacteristicsForAPI(a.Subcategory, &a.AnnouncementCharacteristics)
	case domain.AnnouncementCategoryEquipment:
		return equipmentCharacteristicsForAPI(a.Subcategory, &a.AnnouncementCharacteristics)
	default:
		return nil
	}
}

func serviceCharacteristicsForAPI(sub string, c *domain.AnnouncementCharacteristics) *announcement.CharacteristicsDTO {
	var out announcement.CharacteristicsDTO
	has := false
	if strPtrMeaningful(c.Experience) {
		out.Experience = c.Experience
		has = true
	}
	if strPtrMeaningful(c.Qualification) {
		out.Qualification = c.Qualification
		has = true
	}
	if sub == domain.SubcategoryCoach && strPtrMeaningful(c.StudentSkillLevel) {
		out.StudentSkillLevel = c.StudentSkillLevel
		has = true
	}
	if !has {
		return nil
	}
	return &out
}

func equipmentCharacteristicsForAPI(sub string, c *domain.AnnouncementCharacteristics) *announcement.CharacteristicsDTO {
	var out announcement.CharacteristicsDTO
	has := false
	switch sub {
	case "balls":
		if strPtrMeaningful(c.BallDiameter) {
			out.BallDiameter = c.BallDiameter
			has = true
		}
		if strPtrMeaningful(c.BallMaterial) {
			out.BallMaterial = c.BallMaterial
			has = true
		}
		if strPtrMeaningful(c.BallNumbering) {
			out.BallNumbering = c.BallNumbering
			has = true
		}
		if strPtrMeaningful(c.CueBallColor) {
			out.CueBallColor = c.CueBallColor
			has = true
		}
	case domain.SubcategoryTables:
		if strPtrMeaningful(c.TableManufacturer) {
			out.TableManufacturer = c.TableManufacturer
			has = true
		}
		if strPtrMeaningful(c.TableSize) {
			out.TableSize = c.TableSize
			has = true
		}
		if strPtrMeaningful(c.TableMaterial) {
			out.TableMaterial = c.TableMaterial
			has = true
		}
		if strPtrMeaningful(c.TableFurnitureType) {
			out.TableFurnitureType = c.TableFurnitureType
			has = true
		}
		if strPtrMeaningful(c.TableSlabThickness) {
			out.TableSlabThickness = c.TableSlabThickness
			has = true
		}
	case domain.SubcategoryCues:
		if strPtrMeaningful(c.CueCut) {
			out.CueCut = c.CueCut
			has = true
		}
		if strPtrMeaningful(c.CueMaterial) {
			out.CueMaterial = c.CueMaterial
			has = true
		}
		if strPtrMeaningful(c.CueComposition) {
			out.CueComposition = c.CueComposition
			has = true
		}
		if strPtrMeaningful(c.CueManufacturer) {
			out.CueManufacturer = c.CueManufacturer
			has = true
		}
	case domain.SubcategoryFurniture:
		if strPtrMeaningful(c.FurnitureKind) {
			out.FurnitureKind = c.FurnitureKind
			has = true
		}
	case domain.SubcategoryAccessories:
		if strPtrMeaningful(c.AccessoryType) {
			out.AccessoryType = c.AccessoryType
			has = true
		}
	default:
		return nil
	}
	if !has {
		return nil
	}
	return &out
}

func ToAnnouncementResponse(a *domain.Announcement) announcement.AnnouncementResponse {
	images := make([]string, 0, len(a.Images))
	for _, img := range a.Images {
		images = append(images, img.URL)
	}

	return announcement.AnnouncementResponse{
		ID:                a.ID,
		Slug:              a.Slug,
		Title:             a.Title,
		Description:       a.Description,
		Price:             a.Price,
		PriceType:         string(a.PriceType),
		Currency:          a.Currency,
		Category:          apiResponseCategory(a),
		Subcategory:       apiResponseSubcategory(a),
		Status:            string(a.Status),
		CountryCode:       a.CountryCode,
		City:              a.City,
		Phone:             a.Phone,
		WhatsAppPhone:     a.WhatsAppPhone,
		Condition:         string(a.Condition),
		Images:            images,
		Characteristics:   characteristicsForAPI(a),
		Seller:            ToAnnouncementSeller(a.Seller),
		CreatedAt:         a.CreatedAt,
		UpdatedAt:         a.UpdatedAt,
	}
}

func ToAnnouncementListItem(a *domain.Announcement) announcement.AnnouncementListItem {
	var preview *string
	if len(a.Images) > 0 {
		url := a.Images[0].URL
		preview = &url
	}

	return announcement.AnnouncementListItem{
		ID:                a.ID,
		Slug:              a.Slug,
		Title:             a.Title,
		Description:       a.Description,
		Price:             listPricePtr(a),
		PriceType:         string(a.PriceType),
		Currency:          a.Currency,
		Category:          apiResponseCategory(a),
		Subcategory:       apiResponseSubcategory(a),
		Status:            string(a.Status),
		CountryCode:       a.CountryCode,
		City:              a.City,
		PreviewImage:      preview,
		Condition:         string(a.Condition),
		Characteristics:   characteristicsForAPI(a),
		CreatedAt:         a.CreatedAt,
		UpdatedAt:         a.UpdatedAt,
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

func ToAnnouncementCharacteristics(d announcement.CharacteristicsDTO) domain.AnnouncementCharacteristics {
	return domain.AnnouncementCharacteristics{
		Experience:          d.Experience,
		Qualification:       d.Qualification,
		StudentSkillLevel:   d.StudentSkillLevel,
		BallDiameter:        d.BallDiameter,
		BallMaterial:        d.BallMaterial,
		BallNumbering:       d.BallNumbering,
		CueBallColor:        d.CueBallColor,
		TableManufacturer:   d.TableManufacturer,
		TableSize:           d.TableSize,
		TableMaterial:       d.TableMaterial,
		TableFurnitureType:  d.TableFurnitureType,
		TableSlabThickness:  d.TableSlabThickness,
		AccessoryType:       d.AccessoryType,
		FurnitureKind:       d.FurnitureKind,
		CueCut:              d.CueCut,
		CueMaterial:         d.CueMaterial,
		CueComposition:      d.CueComposition,
		CueManufacturer:     d.CueManufacturer,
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
	if d.CueCut != nil {
		updates["cue_cut"] = *d.CueCut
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
	if d.StudentSkillLevel != nil {
		updates["student_skill_level"] = *d.StudentSkillLevel
	}
	if d.TableFurnitureType != nil {
		updates["table_furniture_type"] = *d.TableFurnitureType
	}
	if d.AccessoryType != nil {
		updates["accessory_type"] = *d.AccessoryType
	}
	if d.FurnitureKind != nil {
		updates["furniture_kind"] = *d.FurnitureKind
	}
}
