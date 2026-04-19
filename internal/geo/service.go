package geo

type GeoService struct {
	repo *GeoRepo
}

func NewGeoService(repo *GeoRepo) *GeoService {
	return &GeoService{repo: repo}
}

func (s *GeoService) GetCountries() []CountryDTO {
	countries := s.repo.GetCountries()
	return ToResponses(countries)
}

func (s *GeoService) GetCities(country string) []string {
	return s.repo.GetCities(country)
}

func (s *GeoService) IsValid(countryCode, city string) bool {
	country := s.repo.GetCountry(countryCode)

	if country.Code == "" {
		return false
	}

	for _, c := range country.Cities {
		if c == city {
			return true
		}
	}

	return false
}

func (s *GeoService) GetCountryName(code string) string {
	return s.repo.GetCountryName(code)
}
