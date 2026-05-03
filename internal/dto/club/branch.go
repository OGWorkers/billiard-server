package club

// CreateBranchRequest — создание филиала (POST /clubs/:id/branches).
type CreateBranchRequest struct {
	City    string `json:"city" binding:"required"`
	Address string `json:"address" binding:"required"`

	ContactPhone *string  `json:"contactPhone"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
}

// UpdateBranchRequest — редактирование филиала (PUT /branches/:id).
type UpdateBranchRequest struct {
	City    *string `json:"city"`
	Address *string `json:"address"`

	ContactPhone *string  `json:"contactPhone"`
	Latitude     *float64 `json:"latitude"`
	Longitude    *float64 `json:"longitude"`
}

// BranchResponse — элемент списка филиалов и ответ POST.
type BranchResponse struct {
	ID       int64 `json:"id"`
	ClubID   int64 `json:"clubId"`
	IsPrimary bool `json:"isPrimary"`

	City    string `json:"city"`
	Address string `json:"address"`

	ContactPhone *string  `json:"contactPhone,omitempty"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
}
