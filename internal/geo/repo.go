package geo

import (
	"encoding/json"
	"os"
)

type GeoRepo struct {
	countries []Country
	index     map[string]Country
}

func NewGeoRepo(path string) (*GeoRepo, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var data []Country
	if err := json.Unmarshal(file, &data); err != nil {
		return nil, err
	}

	index := make(map[string]Country, len(data))
	for _, c := range data {
		index[c.Code] = c
	}

	return &GeoRepo{
		countries: data,
		index:     index,
	}, nil
}

func (r *GeoRepo) GetCountries() []Country {
	return r.countries
}

func (r *GeoRepo) GetCountry(code string) Country {
	return r.index[code]
}

func (r *GeoRepo) GetCities(code string) []string {
	return r.index[code].Cities
}

func (r *GeoRepo) GetCountryName(code string) string {
	if c, ok := r.index[code]; ok {
		return c.Name
	}
	return code
}
