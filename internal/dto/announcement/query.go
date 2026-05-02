package announcement

type ListQuery struct {
	Page  int
	Limit int

	SellerID *int64

	Category    *string
	Subcategory *string
	Status      *string
	Condition   *string
	PriceType   *string

	CountryCode *string
	City        *string

	PriceMin *float64
	PriceMax *float64

	Search *string

	Sort  *string
	Order *string

	// service: master / coach
	Experience    *string
	Qualification *string
	ActionType    *string

	// equipment: balls
	BallDiameter  *string
	BallMaterial  *string
	BallNumbering *string
	CueBallColor  *string

	// equipment: tables
	TableManufacturer  *string
	TableSize          *string
	TableMaterial      *string
	TableSlabThickness *string

	// equipment: cues
	CueView         *string
	CueTrimming     *string
	CueMaterial     *string
	CueComposition  *string
	CueManufacturer *string
}
