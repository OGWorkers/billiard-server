package geocoding

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	ErrAddressNotFound = errors.New("geocoding: address not found")
	ErrUnavailable     = errors.New("geocoding: service unavailable")
)

type Client struct {
	HTTPClient *http.Client
	BaseURL    string
	UserAgent  string
}

func NewClient(userAgent string) *Client {
	if strings.TrimSpace(userAgent) == "" {
		userAgent = "billiard-server/1.0 (club geocoding)"
	}
	return &Client{
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
		BaseURL:    "https://nominatim.openstreetmap.org",
		UserAgent:  userAgent,
	}
}

type nominatimItem struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

// Geocode выполняет прямой запрос к Nominatim (OpenStreetMap). Требуется корректный User-Agent.
func (c *Client) Geocode(ctx context.Context, query string) (lat, lng float64, err error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return 0, 0, ErrAddressNotFound
	}

	u, err := url.Parse(c.BaseURL + "/search")
	if err != nil {
		log.Printf("geocoding: parse URL: %v", err)
		return 0, 0, ErrUnavailable
	}
	q := u.Query()
	q.Set("format", "json")
	q.Set("limit", "1")
	q.Set("q", query)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		log.Printf("geocoding: new request: %v", err)
		return 0, 0, ErrUnavailable
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		log.Printf("geocoding: http error: %v", err)
		return 0, 0, ErrUnavailable
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("geocoding: read body: %v", err)
		return 0, 0, ErrUnavailable
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("geocoding: status %d body=%s", resp.StatusCode, truncateForLog(body))
		return 0, 0, ErrUnavailable
	}

	var items []nominatimItem
	if err := json.Unmarshal(body, &items); err != nil {
		log.Printf("geocoding: json: %v", err)
		return 0, 0, ErrUnavailable
	}
	if len(items) == 0 {
		return 0, 0, ErrAddressNotFound
	}

	lat, err = strconv.ParseFloat(items[0].Lat, 64)
	if err != nil {
		log.Printf("geocoding: parse lat: %v", err)
		return 0, 0, ErrUnavailable
	}
	lng, err = strconv.ParseFloat(items[0].Lon, 64)
	if err != nil {
		log.Printf("geocoding: parse lon: %v", err)
		return 0, 0, ErrUnavailable
	}
	if !isValidCoord(lat, lng) {
		log.Printf("geocoding: invalid coordinates lat=%f lng=%f", lat, lng)
		return 0, 0, ErrUnavailable
	}
	return lat, lng, nil
}

func isValidCoord(lat, lng float64) bool {
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

func truncateForLog(b []byte) string {
	s := string(b)
	if len(s) > 200 {
		return s[:200] + "…"
	}
	return s
}

// ValidatePair проверяет широту/долготу для ручного ввода.
func ValidatePair(lat, lng float64) error {
	if !isValidCoord(lat, lng) {
		return fmt.Errorf("invalid coordinates")
	}
	return nil
}
