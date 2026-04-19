package geo

func ToResponse(country Country) CountryDTO {
	return CountryDTO{
		Code: country.Code,
		Name: country.Name,
	}
}

func ToResponses(countries []Country) []CountryDTO {
	result := make([]CountryDTO, 0, len(countries))

	for _, c := range countries {
		result = append(result, ToResponse(c))
	}

	return result
}
