package admin

type UpdateApplicationRequest struct {
	Action  string `json:"action"`
	Comment string `json:"comment"`
}
