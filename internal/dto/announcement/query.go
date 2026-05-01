package announcement

type ListQuery struct {
	Page  int
	Limit int

	SellerID *int64

	Category    *string
	Subcategory *string
	Status      *string
	Condition   *string

	CountryCode *string
	City        *string

	PriceMin *float64
	PriceMax *float64

	Search *string
}
