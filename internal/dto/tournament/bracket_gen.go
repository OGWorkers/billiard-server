package tournament

type PreviewBracketRequest struct {
	Variant string  `json:"variant"`
	Slots   []int64 `json:"slots"`
}

type PreviewBracketResponse struct {
	Slots   []int64         `json:"slots"`
	Bracket BracketResponse `json:"bracket"`
}

type SaveBracketRequest struct {
	Slots []int64 `json:"slots" binding:"required"`
}
