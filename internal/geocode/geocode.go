// Package geocode calls the Google Geocoding API.
// ZERO_RESULTS is a successful empty place, not a failure. Other errors
// are a real failure and the photo stays failed so a later run can retry it.
package geocode

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/hglattergotz/glance-go/internal/photos"
)

// Result is a reverse-geocode place. Nil fields mean the component was absent.
type Result struct {
	City             *string
	Region           *string
	RegionShort      *string
	Country          *string
	FormattedAddress *string
}

// endpoint is the Google Geocoding URL. Tests replace it with SetEndpoint.
// The mutex keeps a parallel test from racing with a lookup.
var (
	endpointMu sync.RWMutex
	endpoint   = "https://maps.googleapis.com/maps/api/geocode/json"
)

// SetEndpoint replaces the Geocoding URL and returns the previous value.
func SetEndpoint(next string) (previous string) {
	endpointMu.Lock()
	previous = endpoint
	endpoint = next
	endpointMu.Unlock()
	return previous
}

func currentEndpoint() string {
	endpointMu.RLock()
	defer endpointMu.RUnlock()
	return endpoint
}

// Reverse looks up coordinates. A nil result is a failure.
// ZERO_RESULTS returns an empty Result rather than nil.
func Reverse(ctx context.Context, client *http.Client, lat, lon float64, apiKey string) (*Result, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("geocode: api key is empty")
	}
	if client == nil {
		client = http.DefaultClient
	}
	u, err := url.Parse(currentEndpoint())
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("latlng", fmt.Sprintf("%v,%v", lat, lon))
	q.Set("key", apiKey)
	q.Set("result_type", "locality|administrative_area_level_1|country")
	u.RawQuery = q.Encode()
	return fetch(ctx, client, u.String(), true)
}

// Forward looks up an address. ZERO_RESULTS is an error for this path.
func Forward(ctx context.Context, client *http.Client, address, apiKey string) (lat, lon float64, place Result, formatted string, err error) {
	if apiKey == "" {
		return 0, 0, Result{}, "", fmt.Errorf("geocode: api key is empty")
	}
	if client == nil {
		client = http.DefaultClient
	}
	u, err := url.Parse(currentEndpoint())
	if err != nil {
		return 0, 0, Result{}, "", err
	}
	q := u.Query()
	q.Set("address", address)
	q.Set("key", apiKey)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, 0, Result{}, "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, 0, Result{}, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, 0, Result{}, "", err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, 0, Result{}, "", fmt.Errorf("geocode: HTTP %d", resp.StatusCode)
	}
	var parsed geocodeResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, 0, Result{}, "", err
	}
	if parsed.Status == "ZERO_RESULTS" || len(parsed.Results) == 0 {
		if parsed.Status == "ZERO_RESULTS" || parsed.Status == "OK" {
			return 0, 0, Result{}, "", errZero
		}
	}
	if parsed.Status != "OK" {
		return 0, 0, Result{}, "", fmt.Errorf("geocode: %s", parsed.Status)
	}
	first := parsed.Results[0]
	place = parseComponents(first.AddressComponents)
	return first.Geometry.Location.Lat, first.Geometry.Location.Lng, place, first.FormattedAddress, nil
}

// ErrZero is a forward lookup with no results.
var errZero = fmt.Errorf("geocode: zero results")

// IsZero reports a forward ZERO_RESULTS error.
func IsZero(err error) bool { return err == errZero }

func fetch(ctx context.Context, client *http.Client, rawURL string, zeroIsEmpty bool) (*Result, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocode: HTTP %d", resp.StatusCode)
	}
	var parsed geocodeResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if parsed.Status == "ZERO_RESULTS" && zeroIsEmpty {
		return &Result{}, nil
	}
	if parsed.Status != "OK" || len(parsed.Results) == 0 {
		return nil, fmt.Errorf("geocode: %s", parsed.Status)
	}
	out := parseComponents(parsed.Results[0].AddressComponents)
	if parsed.Results[0].FormattedAddress != "" {
		s := parsed.Results[0].FormattedAddress
		out.FormattedAddress = &s
	}
	return &out, nil
}

type geocodeResponse struct {
	Status  string `json:"status"`
	Results []struct {
		FormattedAddress  string `json:"formatted_address"`
		AddressComponents []struct {
			LongName  string   `json:"long_name"`
			ShortName string   `json:"short_name"`
			Types     []string `json:"types"`
		} `json:"address_components"`
		Geometry struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
}

func parseComponents(components []struct {
	LongName  string   `json:"long_name"`
	ShortName string   `json:"short_name"`
	Types     []string `json:"types"`
}) Result {
	var out Result
	for _, c := range components {
		if has(c.Types, "locality") || has(c.Types, "postal_town") {
			s := c.LongName
			out.City = &s
		}
		if has(c.Types, "administrative_area_level_1") {
			longName := c.LongName
			shortName := c.ShortName
			out.Region = &longName
			out.RegionShort = &shortName
		}
		if has(c.Types, "country") {
			s := c.LongName
			out.Country = &s
		}
	}
	return out
}

func has(types []string, want string) bool {
	for _, t := range types {
		if t == want {
			return true
		}
	}
	return false
}

// Stats is one retry pass.
type Stats struct {
	Processed int
	Succeeded int
	Failed    int
	Skipped   bool
}

// Retry geocodes up to limit photos. No API key skips the run and changes nothing.
// delay is the pause between calls. A failure leaves the row failed.
func Retry(ctx context.Context, db *sql.DB, apiKey string, client *http.Client, limit int, delay time.Duration) Stats {
	if apiKey == "" {
		return Stats{Skipped: true}
	}
	if limit < 1 {
		limit = 50
	}
	list, err := photos.FindNeedingGeocode(db, limit)
	if err != nil || len(list) == 0 {
		return Stats{}
	}
	var stats Stats
	for i, photo := range list {
		if ctx.Err() != nil {
			break
		}
		stats.Processed++
		result, err := Reverse(ctx, client, photo.Latitude, photo.Longitude, apiKey)
		if err != nil || result == nil {
			_ = photos.UpdateStatus(db, photo.ID, "failed")
			stats.Failed++
		} else {
			_ = photos.UpdateGeocode(db, photo.ID, result.City, result.Region, result.RegionShort, result.Country, result.FormattedAddress, "success")
			stats.Succeeded++
		}
		if delay > 0 && i < len(list)-1 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return stats
			case <-timer.C:
			}
		}
	}
	return stats
}
