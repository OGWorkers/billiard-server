package domain

import (
	"strings"
	"time"
)

type Announcement struct {
	ID int64 `gorm:"primaryKey"`

	Slug string `gorm:"size:255;uniqueIndex"`

	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`

	Price     float64   `gorm:"not null"`
	PriceType PriceType `gorm:"type:varchar(20);not null"`
	Currency  string    `gorm:"size:10;not null"`

	Category    AnnouncementCategory `gorm:"type:varchar(20);not null;index"`
	Subcategory string               `gorm:"size:30;not null;index"`

	Status AnnouncementStatus `gorm:"type:varchar(20);default:'active';index"`

	CountryCode string `gorm:"size:100;not null"`
	City        string `gorm:"size:100;not null"`

	Phone         string  `gorm:"size:20;not null"`
	WhatsAppPhone *string `gorm:"size:20"`

	Condition AnnouncementCondition `gorm:"type:varchar(10);not null"`

	AnnouncementCharacteristics

	SellerID int64 `gorm:"index;not null"`
	Seller   User  `gorm:"foreignKey:SellerID"`

	Images []AnnouncementImage `gorm:"foreignKey:AnnouncementID;constraint:OnDelete:CASCADE"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type AnnouncementImage struct {
	ID             int64  `gorm:"primaryKey"`
	AnnouncementID int64  `gorm:"index;not null"`
	URL            string `gorm:"size:1024;not null"`
	Position       int    `gorm:"not null"`
}

type AnnouncementCharacteristics struct {
	// service: coach / master (роль в корне объявления — subcategory)
	Experience    *string `gorm:"size:100"`
	Qualification *string `gorm:"size:100"`
	// coach: уровень учеников (см. StudentSkillLevel в domain)
	StudentSkillLevel *string `gorm:"column:student_skill_level;size:100"`

	// equipment: balls
	BallDiameter  *string `gorm:"size:50"`
	BallMaterial  *string `gorm:"size:50"`
	BallNumbering *string `gorm:"size:50"`
	CueBallColor  *string `gorm:"size:50"`

	// equipment: tables (отделка/обивка стола — не категория «мебель» объявления)
	TableManufacturer  *string `gorm:"size:100"`
	TableSize          *string `gorm:"size:50"`
	TableMaterial      *string `gorm:"size:50"`
	TableFurnitureType *string `gorm:"size:100"`
	TableSlabThickness *string `gorm:"size:50"`

	// equipment: subcategory accessories — только мелкие аксессуары
	AccessoryType *string `gorm:"size:100"`
	// equipment: subcategory furniture — отдельная сущность от accessories
	FurnitureKind *string `gorm:"column:furniture_kind;size:100"`

	// equipment: cues
	// Запил кия (ранее cue_trimming в БД переносится в cue_cut миграцией)
	CueCut *string `gorm:"column:cue_cut;size:50"`
	// two_piece | three_piece | shortened | one_piece | four_piece (см. CanonicalCueComposition)
	CueMaterial     *string `gorm:"size:50"`
	CueComposition  *string `gorm:"size:100"`
	CueManufacturer *string `gorm:"size:100"`
}

// CanonicalCueComposition приводит ввод к канону и проверяет допустимость.
func CanonicalCueComposition(s string) (string, bool) {
	t := strings.TrimSpace(strings.ToLower(s))
	t = strings.ReplaceAll(t, "-", "_")
	t = strings.ReplaceAll(t, " ", "_")
	switch t {
	case "two_piece", "twopiece", "2_piece":
		return "two_piece", true
	case "three_piece", "threepiece", "3_piece":
		return "three_piece", true
	case "shortened":
		return "shortened", true
	case "one_piece", "onepiece", "1_piece":
		return "one_piece", true
	case "four_piece", "fourpiece", "4_piece":
		return "four_piece", true
	default:
		return "", false
	}
}

type AnnouncementStatus string
type PriceType string
type AnnouncementCategory string
type AnnouncementCondition string

const (
	AnnouncementStatusActive   AnnouncementStatus = "active"
	AnnouncementStatusInactive AnnouncementStatus = "inactive"

	PriceTypeFixed      PriceType = "fixed"
	PriceTypeNegotiable PriceType = "negotiable"
	PriceTypeHourly     PriceType = "hourly"

	AnnouncementCategoryEquipment AnnouncementCategory = "equipment"
	AnnouncementCategoryService   AnnouncementCategory = "service"

	AnnouncementConditionNew  AnnouncementCondition = "new"
	AnnouncementConditionUsed AnnouncementCondition = "used"
)

func IsValidAnnouncementStatus(s AnnouncementStatus) bool {
	switch s {
	case AnnouncementStatusActive, AnnouncementStatusInactive:
		return true
	default:
		return false
	}
}

func IsValidPriceType(p PriceType) bool {
	switch p {
	case PriceTypeFixed, PriceTypeNegotiable, PriceTypeHourly:
		return true
	default:
		return false
	}
}

func IsValidAnnouncementCategory(c AnnouncementCategory) bool {
	switch c {
	case AnnouncementCategoryEquipment, AnnouncementCategoryService:
		return true
	default:
		return false
	}
}

func IsValidAnnouncementCondition(c AnnouncementCondition) bool {
	switch c {
	case AnnouncementConditionNew, AnnouncementConditionUsed:
		return true
	default:
		return false
	}
}

var equipmentSubcategories = map[string]struct{}{
	"cues":        {},
	"tables":      {},
	"balls":       {},
	"chalk":       {},
	"cases":       {},
	"gloves":      {},
	"accessories": {},
	"furniture":   {},
}

var serviceSubcategories = map[string]struct{}{
	"coach":  {},
	"master": {},
}

// Подкатегории сервисов (объявления category=service).
const (
	SubcategoryCoach  = "coach"
	SubcategoryMaster = "master"
)

// Подкатегории оборудования, для которых задаётся тип предмета.
const (
	SubcategoryAccessories = "accessories"
	SubcategoryFurniture   = "furniture"
	SubcategoryTables      = "tables"
	SubcategoryCues        = "cues"
)

func IsValidSubcategory(category AnnouncementCategory, subcategory string) bool {
	switch category {
	case AnnouncementCategoryEquipment:
		_, ok := equipmentSubcategories[subcategory]
		return ok
	case AnnouncementCategoryService:
		_, ok := serviceSubcategories[subcategory]
		return ok
	default:
		return false
	}
}
