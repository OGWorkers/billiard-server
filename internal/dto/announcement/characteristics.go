package announcement

type CharacteristicsDTO struct {
	Experience    *string `json:"experience,omitempty"`
	Qualification *string `json:"qualification,omitempty"`
	// coach: уровень учеников (StudentSkillLevel в domain)
	StudentSkillLevel *string `json:"studentSkillLevel,omitempty"`

	// equipment: balls
	BallDiameter  *string `json:"ballDiameter,omitempty"`
	BallMaterial  *string `json:"ballMaterial,omitempty"`
	BallNumbering *string `json:"ballNumbering,omitempty"`
	CueBallColor  *string `json:"cueBallColor,omitempty"`

	// equipment: tables
	TableManufacturer  *string `json:"tableManufacturer,omitempty"`
	TableSize          *string `json:"tableSize,omitempty"`
	TableMaterial      *string `json:"tableMaterial,omitempty"`
	TableFurnitureType *string `json:"tableFurnitureType,omitempty"`
	TableSlabThickness *string `json:"tableSlabThickness,omitempty"`

	// equipment: subcategory accessories
	AccessoryType *string `json:"accessoryType,omitempty"`
	// equipment: subcategory furniture (отдельно от accessories)
	FurnitureKind *string `json:"furnitureKind,omitempty"`

	// equipment: cues
	CueCut          *string `json:"cueCut,omitempty"`
	CueMaterial     *string `json:"cueMaterial,omitempty"`
	CueComposition  *string `json:"cueComposition,omitempty"`
	CueManufacturer *string `json:"cueManufacturer,omitempty"`
}
