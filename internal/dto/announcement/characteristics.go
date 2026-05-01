package announcement

type CharacteristicsDTO struct {
	// service: master / coach
	Experience    *string `json:"experience,omitempty"`
	Qualification *string `json:"qualification,omitempty"`
	ActionType    *string `json:"actionType,omitempty"`

	// equipment: balls
	BallDiameter  *string `json:"ballDiameter,omitempty"`
	BallMaterial  *string `json:"ballMaterial,omitempty"`
	BallNumbering *string `json:"ballNumbering,omitempty"`
	CueBallColor  *string `json:"cueBallColor,omitempty"`

	// equipment: tables
	TableManufacturer  *string `json:"tableManufacturer,omitempty"`
	TableSize          *string `json:"tableSize,omitempty"`
	TableMaterial      *string `json:"tableMaterial,omitempty"`
	TableSlabThickness *string `json:"tableSlabThickness,omitempty"`

	// equipment: cues
	CueView         *string `json:"cueView,omitempty"`
	CueTrimming     *string `json:"cueTrimming,omitempty"`
	CueMaterial     *string `json:"cueMaterial,omitempty"`
	CueComposition  *string `json:"cueComposition,omitempty"`
	CueManufacturer *string `json:"cueManufacturer,omitempty"`
}
