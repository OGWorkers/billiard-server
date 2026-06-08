package tournament

type UpdateSeedsRequest struct {
	Order []int64 `json:"order" binding:"required"`
}
