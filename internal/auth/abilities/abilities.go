package abilities

import "billiard-server/internal/domain"

// Ability — действие, которое пользователь может выполнить.
// Гранулярность — типового уровня (UserType): "может ли юзер по типу вообще пытаться делать X".
// Тонкие проверки владения ресурсом (например, isClubManager) выполняются в сервисах.
type Ability string

const (
	ClubCreate         Ability = "club:create"
	AnnouncementCreate Ability = "announcement:create"
)

// byUserType — какие abilities доступны какому типу пользователя.
// Админ (role=admin) минует эту карту и получает все abilities — см. Can.
var byUserType = map[domain.UserType][]Ability{
	domain.UserTypePhysical:  {},
	domain.UserTypeJuridical: {ClubCreate, AnnouncementCreate},
}

func Can(userType domain.UserType, role domain.UserRole, ability Ability) bool {
	if role == domain.RoleAdmin {
		return true
	}

	for _, a := range byUserType[userType] {
		if a == ability {
			return true
		}
	}

	return false
}
