package domain

import "strings"

// StudentSkillLevel — уровень учеников (тренеры / coach). Хранится каноническим snake-free ключом API.
type StudentSkillLevel string

const (
	StudentSkillLevelBeginner       StudentSkillLevel = "beginner"
	StudentSkillLevelIntermediate   StudentSkillLevel = "intermediate"
	StudentSkillLevelAdvanced       StudentSkillLevel = "advanced"
	StudentSkillLevelProfessional   StudentSkillLevel = "professional"
)

// CanonicalStudentSkillLevel нормализует ввод (в т.ч. устаревшие/русские подписи) к канону.
func CanonicalStudentSkillLevel(raw string) (StudentSkillLevel, bool) {
	t := strings.TrimSpace(strings.ToLower(raw))
	switch t {
	case string(StudentSkillLevelBeginner), "начинающий", "начальный":
		return StudentSkillLevelBeginner, true
	case string(StudentSkillLevelIntermediate), "средний":
		return StudentSkillLevelIntermediate, true
	case string(StudentSkillLevelAdvanced), "продвинутый":
		return StudentSkillLevelAdvanced, true
	case string(StudentSkillLevelProfessional), "профессионал", "профи":
		return StudentSkillLevelProfessional, true
	default:
		return "", false
	}
}
