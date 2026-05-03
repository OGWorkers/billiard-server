package club

// ClubListItem — единая модель строки каталога клубов (список / клиент не склеивает getAll+map).
type ClubListItem struct {
	ID          int64   `json:"id"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PhotoURL    *string `json:"photoUrl,omitempty"`

	Country string `json:"country"`

	// BranchCount — число филиалов клуба (агрегат на бэкенде).
	BranchCount int64 `json:"branchCount"`

	// DisplayCity, DisplayAddress — витринный адрес (фильтр → матчинговый филиал; без фильтра → главный филиал).
	DisplayCity    string `json:"displayCity"`
	DisplayAddress string `json:"displayAddress"`

	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`

	ContactPhone *string `json:"contactPhone"`
}

// ClubListResponse — устаревшее имя; то же, что ClubListItem.
type ClubListResponse = ClubListItem
