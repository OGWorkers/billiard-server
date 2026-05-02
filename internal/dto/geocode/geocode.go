package geocode

type Request struct {
	Address string `json:"address" binding:"required"`
}

type Response struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}
