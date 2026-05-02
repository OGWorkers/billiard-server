package sponsor

type ListQuery struct {
	Page  int
	Limit int

	Search   *string
	Currency *string
	Tier     *string

	Sort  *string
	Order *string
}
