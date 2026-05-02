package geocoding

import (
	"billiard-server/internal/net/httpx"
	"errors"
)

// MapToAppError переводит ошибку клиента геокодинга в HTTP-ошибку API.
func MapToAppError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrAddressNotFound) {
		return httpx.ErrGeocodeAddressNotFound()
	}
	if errors.Is(err, ErrUnavailable) {
		return httpx.ErrGeocodeUnavailable()
	}
	return err
}
