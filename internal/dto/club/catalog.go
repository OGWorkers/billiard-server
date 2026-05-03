package club

// ClubCatalogQuery — параметры каталога клубов (GET /api/clubs).
type ClubCatalogQuery struct {
	ManagerID *int64
	Country   *string
	City      *string
	Q         *string
	Page      int
	Limit     int

	// ByActivity — сортировка по числу турниров (как прежний active=true).
	ByActivity bool
}

// ClubListPage — пагинированный список клубов.
type ClubListPage struct {
	Items []ClubListItem `json:"items"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}
