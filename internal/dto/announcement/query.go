package announcement

type ListQuery struct {
	Page  int
	Limit int

	// IDs — batch-выборка по id (GET /announcements?ids=1,2,3).
	IDs []int64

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
	Experience        *string
	Qualification     *string
	StudentSkillLevel *string

	// equipment: balls
	BallDiameter  *string
	BallMaterial  *string
	BallNumbering *string
	CueBallColor  *string

	// equipment: tables
	TableManufacturer   *string
	TableSize           *string
	TableMaterial       *string
	TableFurnitureType  *string
	TableSlabThickness  *string

	// equipment: accessories / мебель (разные подкатегории)
	AccessoryType *string
	FurnitureKind *string

	// equipment: cues
	CueCut          *string
	CueMaterial     *string
	CueComposition  *string
	CueManufacturer *string
}
