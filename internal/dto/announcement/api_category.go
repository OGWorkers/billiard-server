package announcement

import "billiard-server/internal/domain"

// Нормализация контракта фронта (equipment | coach | master) к хранению в БД (equipment | service + subcategory).
const (
	APICategoryEquipment = "equipment"
	APICategoryCoach     = "coach"
	APICategoryMaster    = "master"
)

// NormalizeCreateCategoryFromAPI приводит category/subcategory к доменным значениям до валидации.
func NormalizeCreateCategoryFromAPI(req *CreateAnnouncementRequest) {
	switch req.Category {
	case APICategoryCoach:
		req.Category = string(domain.AnnouncementCategoryService)
		req.Subcategory = domain.SubcategoryCoach
	case APICategoryMaster:
		req.Category = string(domain.AnnouncementCategoryService)
		req.Subcategory = domain.SubcategoryMaster
	}
}

// NormalizeUpdateCategoryFromAPI: coach/master в теле PATCH → service + нужная подкатегория.
func NormalizeUpdateCategoryFromAPI(req *UpdateAnnouncementRequest) {
	if req.Category == nil {
		return
	}
	switch *req.Category {
	case APICategoryCoach:
		svc := string(domain.AnnouncementCategoryService)
		req.Category = &svc
		coach := domain.SubcategoryCoach
		req.Subcategory = &coach
	case APICategoryMaster:
		svc := string(domain.AnnouncementCategoryService)
		req.Category = &svc
		master := domain.SubcategoryMaster
		req.Subcategory = &master
	}
}

// NormalizeListQueryCategory: фильтр ?category=coach|master → service + subcategory.
func NormalizeListQueryCategory(q *ListQuery) {
	if q.Category == nil {
		return
	}
	switch *q.Category {
	case APICategoryCoach:
		svc := string(domain.AnnouncementCategoryService)
		q.Category = &svc
		coach := domain.SubcategoryCoach
		q.Subcategory = &coach
	case APICategoryMaster:
		svc := string(domain.AnnouncementCategoryService)
		q.Category = &svc
		master := domain.SubcategoryMaster
		q.Subcategory = &master
	}
}
