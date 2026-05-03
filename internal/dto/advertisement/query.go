package advertisement

type ListQuery struct {
	Page  int
	Limit int

	Search *string
}
