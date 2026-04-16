package club

// This is fields of user
type ClubManagerRequest struct {
	UserID int64 `json:"userId" binding:"required"`
}
