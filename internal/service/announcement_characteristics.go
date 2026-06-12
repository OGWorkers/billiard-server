package service

import (
	"strings"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/announcement"
	"billiard-server/internal/net/httpx"
)

func strSentinel(p *string) bool {
	return p != nil && strings.TrimSpace(*p) != ""
}

func validateCharacteristicsForSubcategory(
	category domain.AnnouncementCategory,
	subcategory string,
	ch *announcement.CharacteristicsDTO,
) error {
	if ch == nil {
		return nil
	}

	switch category {
	case domain.AnnouncementCategoryService:
		return validateServiceCharacteristics(subcategory, ch)
	case domain.AnnouncementCategoryEquipment:
		return validateEquipmentCharacteristics(subcategory, ch)
	default:
		return httpx.ErrBadRequest("Недопустимая категория")
	}
}

func validateServiceCharacteristics(sub string, ch *announcement.CharacteristicsDTO) error {
	if err := denyEquipmentCharacteristics(ch, "объявления об услуге"); err != nil {
		return err
	}

	switch sub {
	case domain.SubcategoryCoach:
		return nil
	case domain.SubcategoryMaster:
		if strSentinel(ch.StudentSkillLevel) {
			return httpx.ErrBadRequest("studentSkillLevel допустим только для подкатегории coach")
		}
		return nil
	default:
		return httpx.ErrBadRequest("Недопустимая подкатегория услуг")
	}
}

func validateEquipmentCharacteristics(sub string, ch *announcement.CharacteristicsDTO) error {
	if err := denyServiceCharacteristics(ch, "объявления об оборудовании"); err != nil {
		return err
	}

	switch sub {
	case domain.SubcategoryCues:
		return denyUnlessOnlyCue(ch)
	case domain.SubcategoryTables:
		return denyUnlessOnlyTables(ch)
	case "balls":
		return denyUnlessOnlyBalls(ch)
	case domain.SubcategoryAccessories:
		if strSentinel(ch.FurnitureKind) {
			return httpx.ErrBadRequest("furnitureKind допустим только для подкатегории furniture")
		}
		return denyUnlessOnlyAccessory(ch)
	case domain.SubcategoryFurniture:
		if strSentinel(ch.AccessoryType) {
			return httpx.ErrBadRequest("accessoryType допустим только для подкатегории accessories")
		}
		return denyUnlessOnlyFurniture(ch)
	case "chalk", "cases", "gloves":
		return denyUnlessNoTypedEquipment(ch)
	default:
		return httpx.ErrBadRequest("Недопустимая подкатегория оборудования")
	}
}

func denyServiceCharacteristics(ch *announcement.CharacteristicsDTO, ctx string) error {
	if strSentinel(ch.Experience) || strSentinel(ch.Qualification) || strSentinel(ch.StudentSkillLevel) {
		return httpx.ErrBadRequest("Недопустимые характеристики для " + ctx)
	}
	return nil
}

func denyEquipmentCharacteristics(ch *announcement.CharacteristicsDTO, ctx string) error {
	if anyBall(ch) || anyTable(ch) || anyCue(ch) || strSentinel(ch.AccessoryType) || strSentinel(ch.FurnitureKind) {
		return httpx.ErrBadRequest("Недопустимые характеристики для " + ctx)
	}
	return nil
}

func anyBall(ch *announcement.CharacteristicsDTO) bool {
	return strSentinel(ch.BallDiameter) || strSentinel(ch.BallMaterial) || strSentinel(ch.BallNumbering) || strSentinel(ch.CueBallColor)
}

func anyTable(ch *announcement.CharacteristicsDTO) bool {
	return strSentinel(ch.TableManufacturer) || strSentinel(ch.TableSize) || strSentinel(ch.TableMaterial) ||
		strSentinel(ch.TableFurnitureType) || strSentinel(ch.TableSlabThickness)
}

func anyCue(ch *announcement.CharacteristicsDTO) bool {
	return strSentinel(ch.CueCut) || strSentinel(ch.CueMaterial) || strSentinel(ch.CueComposition) || strSentinel(ch.CueManufacturer)
}

func denyUnlessOnlyCue(ch *announcement.CharacteristicsDTO) error {
	if anyBall(ch) || anyTable(ch) || strSentinel(ch.AccessoryType) || strSentinel(ch.FurnitureKind) {
		return httpx.ErrBadRequest("Недопустимые характеристики для cues")
	}
	return nil
}

func denyUnlessOnlyTables(ch *announcement.CharacteristicsDTO) error {
	if anyBall(ch) || anyCue(ch) || strSentinel(ch.AccessoryType) || strSentinel(ch.FurnitureKind) {
		return httpx.ErrBadRequest("Недопустимые характеристики для tables")
	}
	return nil
}

func denyUnlessOnlyBalls(ch *announcement.CharacteristicsDTO) error {
	if anyTable(ch) || anyCue(ch) || strSentinel(ch.AccessoryType) || strSentinel(ch.FurnitureKind) {
		return httpx.ErrBadRequest("Недопустимые характеристики для balls")
	}
	return nil
}

func denyUnlessOnlyAccessory(ch *announcement.CharacteristicsDTO) error {
	if anyBall(ch) || anyTable(ch) || anyCue(ch) || strSentinel(ch.FurnitureKind) {
		return httpx.ErrBadRequest("Недопустимые характеристики для accessories")
	}
	return nil
}

func denyUnlessOnlyFurniture(ch *announcement.CharacteristicsDTO) error {
	if anyBall(ch) || anyTable(ch) || anyCue(ch) || strSentinel(ch.AccessoryType) {
		return httpx.ErrBadRequest("Недопустимые характеристики для furniture")
	}
	return nil
}

func denyUnlessNoTypedEquipment(ch *announcement.CharacteristicsDTO) error {
	if anyBall(ch) || anyTable(ch) || anyCue(ch) || strSentinel(ch.AccessoryType) || strSentinel(ch.FurnitureKind) {
		return httpx.ErrBadRequest("Недопустимые характеристики для этой подкатегории")
	}
	return nil
}

func normalizeStudentSkillLevelInPlace(ch *announcement.CharacteristicsDTO) error {
	if ch == nil || ch.StudentSkillLevel == nil {
		return nil
	}
	trim := strings.TrimSpace(*ch.StudentSkillLevel)
	ch.StudentSkillLevel = &trim
	if trim == "" {
		return nil
	}
	canon, ok := domain.CanonicalStudentSkillLevel(trim)
	if !ok {
		return httpx.ErrBadRequest("studentSkillLevel должен быть: beginner, intermediate, advanced или professional")
	}
	s := string(canon)
	ch.StudentSkillLevel = &s
	return nil
}
