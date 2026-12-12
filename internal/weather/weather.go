// Package weather talks to the Google Weather API and the on-disk cache.
// The cache key includes the unit system, so imperial and metric do not
// share an entry. Clearing a location removes both the old key and the new one.
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// baseURL is the Google Weather API root. Tests replace it with SetBaseURL.
// The mutex keeps a parallel test from racing with a fetch.
var (
	baseMu  sync.RWMutex
	baseURL = "https://weather.googleapis.com/v1"
)

// SetBaseURL replaces the Weather API root and returns the previous value.
func SetBaseURL(next string) (previous string) {
	baseMu.Lock()
	previous = baseURL
	baseURL = next
	baseMu.Unlock()
	return previous
}

func currentBaseURL() string {
	baseMu.RLock()
	defer baseMu.RUnlock()
	return baseURL
}

// LocationKey is lat,lon rounded to 2 decimals, plus the unit system.
func LocationKey(lat, lon float64, units string) string {
	return CoordKey(lat, lon) + "," + units
}

// CoordKey is the old cache key: lat and lon rounded to 2 decimals.
func CoordKey(lat, lon float64) string {
	return fmt.Sprintf("%s,%s", fixed2(lat), fixed2(lon))
}

func fixed2(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

type cacheFile struct {
	Version int                   `json:"version"`
	Entries map[string]cacheEntry `json:"entries"`
}

type cacheEntry struct {
	Data        Normalized `json:"data"`
	CachedAt    string     `json:"cachedAt"`
	ExpiresAt   string     `json:"expiresAt"`
	LocationKey string     `json:"locationKey"`
}

// Normalized is the shape stored in the cache, before emoji labels.
type Normalized struct {
	Current   Current  `json:"current"`
	Hourly    []Hourly `json:"hourly"`
	Daily     []Daily  `json:"daily"`
	Alerts    []any    `json:"alerts"`
	Location  LatLon   `json:"location"`
	Units     string   `json:"units"`
	FetchedAt string   `json:"fetchedAt"`
}

// LatLon is the coordinates the fetch used.
type LatLon struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Current is the current conditions block.
type Current struct {
	Time          string  `json:"time"`
	Timezone      string  `json:"timezone"`
	IsDaytime     bool    `json:"isDaytime"`
	Temperature   int     `json:"temperature"`
	FeelsLike     int     `json:"feelsLike"`
	Humidity      int     `json:"humidity"`
	DewPoint      int     `json:"dewPoint"`
	UVIndex       int     `json:"uvIndex"`
	WindSpeed     int     `json:"windSpeed"`
	WindDirection string  `json:"windDirection"`
	WindDegrees   int     `json:"windDegrees"`
	PrecipChance  int     `json:"precipChance"`
	PrecipType    string  `json:"precipType"`
	CloudCover    int     `json:"cloudCover"`
	Visibility    float64 `json:"visibility"`
	Description   string  `json:"description"`
	ConditionType string  `json:"conditionType"`
	IconURI       string  `json:"iconUri"`
}

// Hourly is one hour of forecast.
type Hourly struct {
	Time          string `json:"time"`
	Temperature   int    `json:"temperature"`
	FeelsLike     int    `json:"feelsLike"`
	Humidity      int    `json:"humidity"`
	UVIndex       int    `json:"uvIndex"`
	WindSpeed     int    `json:"windSpeed"`
	WindDirection string `json:"windDirection"`
	PrecipChance  int    `json:"precipChance"`
	PrecipType    string `json:"precipType"`
	Description   string `json:"description"`
	ConditionType string `json:"conditionType"`
	IconURI       string `json:"iconUri"`
	IsDaytime     bool   `json:"isDaytime"`
}

// Daily is one day of forecast.
type Daily struct {
	Date          string `json:"date"`
	High          int    `json:"high"`
	Low           int    `json:"low"`
	Description   string `json:"description"`
	ConditionType string `json:"conditionType"`
	IconURI       string `json:"iconUri"`
	PrecipChance  int    `json:"precipChance"`
	PrecipType    string `json:"precipType"`
	WindSpeed     int    `json:"windSpeed"`
	WindDirection string `json:"windDirection"`
	UVIndex       int    `json:"uvIndex"`
	Humidity      int    `json:"humidity"`
	Sunrise       string `json:"sunrise"`
	Sunset        string `json:"sunset"`
	MoonPhase     string `json:"moonPhase"`
}

// CachePath is data/weather/cache.json beside the data directory.
func CachePath(dataDir string) string {
	return filepath.Join(dataDir, "weather", "cache.json")
}

func readCache(path string) cacheFile {
	data, err := os.ReadFile(path)
	if err != nil {
		return cacheFile{Version: 1, Entries: map[string]cacheEntry{}}
	}
	var file cacheFile
	if err := json.Unmarshal(data, &file); err != nil || file.Entries == nil {
		return cacheFile{Version: 1, Entries: map[string]cacheEntry{}}
	}
	if file.Version == 0 {
		file.Version = 1
	}
	return file
}

func writeCache(path string, file cacheFile) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	if file.Entries == nil {
		file.Entries = map[string]cacheEntry{}
	}
	file.Version = 1
	body, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, append(body, '\n'), 0o644)
}

// GetCached returns a live entry for the unit-aware key.
func GetCached(path string, lat, lon float64, units string, now time.Time) (Normalized, bool) {
	key := LocationKey(lat, lon, units)
	file := readCache(path)
	entry, ok := file.Entries[key]
	if !ok {
		return Normalized{}, false
	}
	expires, err := time.Parse(time.RFC3339, entry.ExpiresAt)
	if err != nil || !now.Before(expires) {
		return Normalized{}, false
	}
	return entry.Data, true
}

// SetCached stores data under the unit-aware key.
func SetCached(path string, lat, lon float64, units string, data Normalized, ttl time.Duration, now time.Time) {
	key := LocationKey(lat, lon, units)
	file := readCache(path)
	file.Entries[key] = cacheEntry{
		Data:        data,
		CachedAt:    now.UTC().Format(time.RFC3339),
		ExpiresAt:   now.Add(ttl).UTC().Format(time.RFC3339),
		LocationKey: key,
	}
	writeCache(path, file)
}

// ClearLocation removes the old coordinate key and every unit-specific key for it.
func ClearLocation(path string, lat, lon float64) {
	prefix := CoordKey(lat, lon)
	file := readCache(path)
	changed := false
	for key := range file.Entries {
		if key == prefix || strings.HasPrefix(key, prefix+",") {
			delete(file.Entries, key)
			changed = true
		}
	}
	if changed {
		writeCache(path, file)
	}
}

// Fetch loads current, hourly, and daily conditions.
func Fetch(ctx context.Context, client *http.Client, apiKey string, lat, lon float64, units string, now time.Time) (Normalized, error) {
	if client == nil {
		client = http.DefaultClient
	}
	system := "IMPERIAL"
	if units == "metric" {
		system = "METRIC"
	}
	current, err := getJSON(ctx, client, "/currentConditions:lookup", apiKey, map[string]string{
		"location.latitude":  strconv.FormatFloat(lat, 'f', -1, 64),
		"location.longitude": strconv.FormatFloat(lon, 'f', -1, 64),
		"unitsSystem":        system,
	})
	if err != nil {
		return Normalized{}, err
	}
	hourly, err := getJSON(ctx, client, "/forecast/hours:lookup", apiKey, map[string]string{
		"location.latitude":  strconv.FormatFloat(lat, 'f', -1, 64),
		"location.longitude": strconv.FormatFloat(lon, 'f', -1, 64),
		"hours":              "24",
		"unitsSystem":        system,
	})
	if err != nil {
		return Normalized{}, err
	}
	daily, err := getJSON(ctx, client, "/forecast/days:lookup", apiKey, map[string]string{
		"location.latitude":  strconv.FormatFloat(lat, 'f', -1, 64),
		"location.longitude": strconv.FormatFloat(lon, 'f', -1, 64),
		"days":               "10",
		"pageSize":           "10",
		"unitsSystem":        system,
	})
	if err != nil {
		return Normalized{}, err
	}
	out := Normalized{
		Current:   normalizeCurrent(current),
		Hourly:    normalizeHourly(asArray(hourly["forecastHours"])),
		Daily:     normalizeDaily(asArray(daily["forecastDays"])),
		Alerts:    []any{},
		Location:  LatLon{Latitude: lat, Longitude: lon},
		Units:     units,
		FetchedAt: now.UTC().Format(time.RFC3339),
	}
	return out, nil
}

func getJSON(ctx context.Context, client *http.Client, endpoint, apiKey string, params map[string]string) (map[string]any, error) {
	u, err := url.Parse(strings.TrimRight(currentBaseURL(), "/") + endpoint)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("key", apiKey)
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather: HTTP %d", resp.StatusCode)
	}
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	return parsed, nil
}

func normalizeCurrent(data map[string]any) Current {
	return Current{
		Time:          asString(data["currentTime"]),
		Timezone:      or(nestedString(data, "timeZone", "id"), "UTC"),
		IsDaytime:     asBool(data["isDaytime"]),
		Temperature:   round(nestedFloat(data, "temperature", "degrees")),
		FeelsLike:     round(nestedFloat(data, "feelsLikeTemperature", "degrees")),
		Humidity:      asInt(data["relativeHumidity"]),
		DewPoint:      round(nestedFloat(data, "dewPoint", "degrees")),
		UVIndex:       asInt(data["uvIndex"]),
		WindSpeed:     round(nestedFloat(data, "wind", "speed", "value")),
		WindDirection: or(nestedString(data, "wind", "direction", "cardinal"), "N"),
		WindDegrees:   asInt(dig(data, "wind", "direction", "degrees")),
		PrecipChance:  asInt(dig(data, "precipitation", "probability", "percent")),
		PrecipType:    or(nestedString(data, "precipitation", "probability", "type"), "NONE"),
		CloudCover:    asInt(data["cloudCover"]),
		Visibility:    nestedFloat(data, "visibility", "distance"),
		Description:   or(nestedString(data, "weatherCondition", "description", "text"), "Unknown"),
		ConditionType: or(nestedString(data, "weatherCondition", "type"), "UNKNOWN"),
		IconURI:       nestedString(data, "weatherCondition", "iconBaseUri"),
	}
}

func normalizeHourly(hours []any) []Hourly {
	out := make([]Hourly, 0, len(hours))
	for _, raw := range hours {
		hour, _ := raw.(map[string]any)
		out = append(out, Hourly{
			Time:          hourTime(hour),
			Temperature:   round(nestedFloat(hour, "temperature", "degrees")),
			FeelsLike:     round(nestedFloat(hour, "feelsLikeTemperature", "degrees")),
			Humidity:      asInt(hour["relativeHumidity"]),
			UVIndex:       asInt(hour["uvIndex"]),
			WindSpeed:     round(nestedFloat(hour, "wind", "speed", "value")),
			WindDirection: or(nestedString(hour, "wind", "direction", "cardinal"), "N"),
			PrecipChance:  asInt(dig(hour, "precipitation", "probability", "percent")),
			PrecipType:    or(nestedString(hour, "precipitation", "probability", "type"), "NONE"),
			Description:   or(nestedString(hour, "weatherCondition", "description", "text"), "Unknown"),
			ConditionType: or(nestedString(hour, "weatherCondition", "type"), "UNKNOWN"),
			IconURI:       nestedString(hour, "weatherCondition", "iconBaseUri"),
			IsDaytime:     asBool(hour["isDaytime"]),
		})
	}
	return out
}

func normalizeDaily(days []any) []Daily {
	out := make([]Daily, 0, len(days))
	for _, raw := range days {
		day, _ := raw.(map[string]any)
		forecast, _ := day["daytimeForecast"].(map[string]any)
		if forecast == nil {
			forecast, _ = day["nighttimeForecast"].(map[string]any)
		}
		if forecast == nil {
			forecast = map[string]any{}
		}
		uv := asInt(forecast["uvIndex"])
		if uv == 0 {
			uv = asInt(dig(day, "daytimeForecast", "uvIndex"))
		}
		out = append(out, Daily{
			Date:          dayDate(day),
			High:          round(nestedFloat(day, "maxTemperature", "degrees")),
			Low:           round(nestedFloat(day, "minTemperature", "degrees")),
			Description:   or(nestedString(forecast, "weatherCondition", "description", "text"), "Unknown"),
			ConditionType: or(nestedString(forecast, "weatherCondition", "type"), "UNKNOWN"),
			IconURI:       nestedString(forecast, "weatherCondition", "iconBaseUri"),
			PrecipChance:  asInt(dig(forecast, "precipitation", "probability", "percent")),
			PrecipType:    or(nestedString(forecast, "precipitation", "probability", "type"), "NONE"),
			WindSpeed:     round(nestedFloat(forecast, "wind", "speed", "value")),
			WindDirection: or(nestedString(forecast, "wind", "direction", "cardinal"), "N"),
			UVIndex:       uv,
			Sunrise:       nestedString(day, "sunEvents", "sunriseTime"),
			Sunset:        nestedString(day, "sunEvents", "sunsetTime"),
			MoonPhase:     nestedString(day, "moonEvents", "moonPhase"),
		})
	}
	return out
}

func hourTime(hour map[string]any) string {
	if s := nestedString(hour, "interval", "startTime"); s != "" {
		return s
	}
	dt, _ := hour["displayDateTime"].(map[string]any)
	if dt == nil {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:00", asInt(dt["year"]), asInt(dt["month"]), asInt(dt["day"]), asInt(dt["hours"]), asInt(dt["minutes"]))
}

func dayDate(day map[string]any) string {
	if dt, ok := day["displayDate"].(map[string]any); ok {
		return fmt.Sprintf("%04d-%02d-%02d", asInt(dt["year"]), asInt(dt["month"]), asInt(dt["day"]))
	}
	if s := nestedString(day, "interval", "startTime"); s != "" {
		if i := strings.IndexByte(s, 'T'); i > 0 {
			return s[:i]
		}
		return s
	}
	return ""
}

func dig(m map[string]any, path ...string) any {
	var cur any = m
	for _, p := range path {
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = obj[p]
	}
	return cur
}

func nestedFloat(m map[string]any, path ...string) float64 {
	return asFloat(dig(m, path...))
}

func nestedString(m map[string]any, path ...string) string {
	if len(path) == 0 {
		return ""
	}
	// last segment may have a default applied by the caller
	return asString(dig(m, path...))
}

func asArray(v any) []any {
	a, _ := v.([]any)
	if a == nil {
		return []any{}
	}
	return a
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func asBool(v any) bool {
	b, _ := v.(bool)
	return b
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	default:
		return 0
	}
}

func asInt(v any) int {
	return int(asFloat(v))
}

func round(v float64) int {
	return int(math.Round(v))
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// Emoji maps a condition type to the day or night glyph.
func Emoji(conditionType string, daytime bool) string {
	table := map[string][2]string{
		"CLEAR":         {"☀️", "🌙"},
		"MOSTLY_CLEAR":  {"🌤️", "🌙"},
		"PARTLY_CLOUDY": {"⛅", "☁️"},
		"MOSTLY_CLOUDY": {"🌥️", "☁️"},
		"CLOUDY":        {"☁️", "☁️"},
		"OVERCAST":      {"☁️", "☁️"},
		"FOG":           {"🌫️", "🌫️"},
		"LIGHT_FOG":     {"🌫️", "🌫️"},
		"DRIZZLE":       {"🌧️", "🌧️"},
		"LIGHT_RAIN":    {"🌧️", "🌧️"},
		"RAIN":          {"🌧️", "🌧️"},
		"HEAVY_RAIN":    {"🌧️", "🌧️"},
		"SHOWERS":       {"🌦️", "🌧️"},
		"THUNDERSTORM":  {"⛈️", "⛈️"},
		"THUNDERSTORMS": {"⛈️", "⛈️"},
		"LIGHT_SNOW":    {"🌨️", "🌨️"},
		"SNOW":          {"❄️", "❄️"},
		"HEAVY_SNOW":    {"❄️", "❄️"},
		"BLIZZARD":      {"🌨️", "🌨️"},
		"SLEET":         {"🌨️", "🌨️"},
		"FREEZING_RAIN": {"🌧️", "🌧️"},
		"HAIL":          {"🌨️", "🌨️"},
		"WINDY":         {"💨", "💨"},
		"TORNADO":       {"🌪️", "🌪️"},
		"HURRICANE":     {"🌀", "🌀"},
	}
	pair, ok := table[conditionType]
	if !ok {
		if daytime {
			return "🌤️"
		}
		return "🌙"
	}
	if daytime {
		return pair[0]
	}
	return pair[1]
}

// PrecipEmoji maps a precipitation type.
func PrecipEmoji(kind string) string {
	switch kind {
	case "RAIN":
		return "🌧️"
	case "SNOW":
		return "❄️"
	case "MIXED":
		return "🌨️"
	default:
		return ""
	}
}

// UVDescription maps an index to the five labels.
func UVDescription(index int) string {
	switch {
	case index <= 2:
		return "Low"
	case index <= 5:
		return "Moderate"
	case index <= 7:
		return "High"
	case index <= 10:
		return "Very High"
	default:
		return "Extreme"
	}
}

// WindArrow maps a cardinal direction.
func WindArrow(cardinal string) string {
	arrows := map[string]string{
		"N": "↓", "NNE": "↓", "NE": "↙", "ENE": "←", "E": "←", "ESE": "←",
		"SE": "↖", "SSE": "↑", "S": "↑", "SSW": "↑", "SW": "↗", "WSW": "→",
		"W": "→", "WNW": "→", "NW": "↘", "NNW": "↓",
	}
	if a, ok := arrows[cardinal]; ok {
		return a
	}
	return "→"
}

// Response is the JSON body of GET /api/weather.
func Response(data Normalized, city, state, country, units, timeFormat string) map[string]any {
	if data.Alerts == nil {
		data.Alerts = []any{}
	}
	todayHigh := data.Current.Temperature
	todayLow := data.Current.Temperature
	sunrise, sunset := "", ""
	todayDesc := data.Current.Description
	todayIcon := Emoji(data.Current.ConditionType, true)
	if len(data.Daily) > 0 {
		if data.Daily[0].High != 0 {
			todayHigh = data.Daily[0].High
		}
		if data.Daily[0].Low != 0 {
			todayLow = data.Daily[0].Low
		}
		sunrise = data.Daily[0].Sunrise
		sunset = data.Daily[0].Sunset
		if data.Daily[0].Description != "" {
			todayDesc = data.Daily[0].Description
		}
		todayIcon = Emoji(data.Daily[0].ConditionType, true)
	}
	rawCity := city
	if city == "" {
		city = "Unknown"
	}
	hourly := make([]any, 0, len(data.Hourly))
	for i, hour := range data.Hourly {
		hourly = append(hourly, map[string]any{
			"time": hour.Time, "temperature": hour.Temperature, "feelsLike": hour.FeelsLike,
			"humidity": hour.Humidity, "windSpeed": hour.WindSpeed, "windDirection": hour.WindDirection,
			"precipChance": hour.PrecipChance, "precipType": hour.PrecipType, "precipIcon": PrecipEmoji(hour.PrecipType),
			"description": hour.Description, "conditionType": hour.ConditionType,
			"icon": Emoji(hour.ConditionType, hour.IsDaytime), "isDaytime": hour.IsDaytime, "isNow": i == 0,
		})
	}
	forecast := make([]any, 0, len(data.Daily))
	for _, day := range data.Daily {
		forecast = append(forecast, map[string]any{
			"date": day.Date, "high": day.High, "low": day.Low, "description": day.Description,
			"conditionType": day.ConditionType, "icon": Emoji(day.ConditionType, true),
			"precipChance": day.PrecipChance, "precipType": day.PrecipType, "precipIcon": PrecipEmoji(day.PrecipType),
			"windSpeed": day.WindSpeed, "windDirection": day.WindDirection, "windArrow": WindArrow(day.WindDirection),
			"uvIndex": day.UVIndex, "uvDescription": UVDescription(day.UVIndex),
			"sunrise": day.Sunrise, "sunset": day.Sunset, "moonPhase": day.MoonPhase,
		})
	}
	tempUnit, speedUnit := "°F", "mph"
	if units == "metric" {
		tempUnit, speedUnit = "°C", "km/h"
	}
	parts := []string{}
	if rawCity != "" {
		parts = append(parts, rawCity)
	}
	if state != "" {
		parts = append(parts, state)
	}
	return map[string]any{
		"current": map[string]any{
			"temperature": data.Current.Temperature, "feelsLike": data.Current.FeelsLike,
			"humidity": data.Current.Humidity, "dewPoint": data.Current.DewPoint,
			"uvIndex": data.Current.UVIndex, "uvDescription": UVDescription(data.Current.UVIndex),
			"windSpeed": data.Current.WindSpeed, "windDirection": data.Current.WindDirection,
			"windArrow":    WindArrow(data.Current.WindDirection),
			"precipChance": data.Current.PrecipChance, "precipType": data.Current.PrecipType,
			"precipIcon": PrecipEmoji(data.Current.PrecipType),
			"cloudCover": data.Current.CloudCover, "visibility": data.Current.Visibility,
			"description": data.Current.Description, "conditionType": data.Current.ConditionType,
			"icon":      Emoji(data.Current.ConditionType, data.Current.IsDaytime),
			"isDaytime": data.Current.IsDaytime, "time": data.Current.Time, "timezone": data.Current.Timezone,
		},
		"today": map[string]any{
			"high": todayHigh, "low": todayLow, "sunrise": sunrise, "sunset": sunset,
			"description": todayDesc, "icon": todayIcon,
		},
		"hourly":   hourly,
		"forecast": forecast,
		"alerts":   data.Alerts,
		"location": map[string]any{
			"latitude": data.Location.Latitude, "longitude": data.Location.Longitude,
			"city": city, "state": state, "country": country,
			"displayName": strings.Join(parts, ", "),
		},
		"units": map[string]any{
			"temperature": tempUnit, "speed": speedUnit, "system": units,
		},
		"timeFormat":  timeFormat,
		"lastUpdated": data.FetchedAt,
	}
}
