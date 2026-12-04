package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/hglattergotz/glance-go/internal/geocode"
	"github.com/hglattergotz/glance-go/internal/jsonx"
	"github.com/hglattergotz/glance-go/internal/weather"
)

func (a *App) getWeather(w http.ResponseWriter, r *http.Request) {
	cfg, err := a.Config.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch weather data", "Failed to fetch weather data")
		return
	}
	apiKey, _ := cfg.Get("google").Get("apiKey").String()
	if apiKey == "" {
		writeError(w, http.StatusInternalServerError, "Google API key not configured", "Google API key not configured")
		return
	}
	loc := cfg.Get("modules").Get("weather").Get("location")
	if loc == nil || !loc.IsObject() {
		writeError(w, http.StatusBadRequest, "Weather location not configured", "Weather location not configured")
		return
	}
	lat, latOK := loc.Get("latitude").Float()
	lon, lonOK := loc.Get("longitude").Float()
	if !latOK || !lonOK {
		writeError(w, http.StatusBadRequest, "Weather location not configured", "Weather location not configured")
		return
	}
	weatherNode := cfg.Get("modules").Get("weather")
	units, _ := weatherNode.Get("units").String()
	if units == "" {
		units = "imperial"
	}
	ttl := 60
	if n, ok := weatherNode.Get("cache").Get("ttlMinutes").Float(); ok && int(n) != 0 {
		ttl = int(n)
	}
	city, _ := loc.Get("city").String()
	state, _ := loc.Get("state").String()
	country, _ := loc.Get("country").String()
	timeFormat, _ := cfg.Get("modules").Get("clock").Get("timeFormat").String()
	if timeFormat == "" {
		timeFormat = "12h"
	}
	now := a.now()
	path := weather.CachePath(a.DataDir)
	data, ok := weather.GetCached(path, lat, lon, units, now)
	if !ok {
		data, err = weather.Fetch(r.Context(), a.HTTP, apiKey, lat, lon, units, now)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to fetch weather data", "Failed to fetch weather data")
			return
		}
		weather.SetCached(path, lat, lon, units, data, time.Duration(ttl)*time.Minute, now)
	}
	writeJSON(w, http.StatusOK, weather.Response(data, city, state, country, units, timeFormat))
}

func (a *App) postWeatherLocation(w http.ResponseWriter, r *http.Request) {
	body, err := readValue(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save weather location", "Failed to save weather location")
		return
	}
	obj, ok := asMap(body)
	if !ok {
		writeError(w, http.StatusBadRequest, "latitude and longitude are required and must be numbers", "latitude and longitude are required and must be numbers")
		return
	}
	lat, latOK := numberOf(obj["latitude"])
	lon, lonOK := numberOf(obj["longitude"])
	if !latOK || !lonOK {
		writeError(w, http.StatusBadRequest, "latitude and longitude are required and must be numbers", "latitude and longitude are required and must be numbers")
		return
	}
	city, cityOK := textOf(obj["city"])
	if !cityOK || city == "" {
		writeError(w, http.StatusBadRequest, "city is required and must be a string", "city is required and must be a string")
		return
	}
	if lat < -90 || lat > 90 {
		writeError(w, http.StatusBadRequest, "latitude must be between -90 and 90", "latitude must be between -90 and 90")
		return
	}
	if lon < -180 || lon > 180 {
		writeError(w, http.StatusBadRequest, "longitude must be between -180 and 180", "longitude must be between -180 and 180")
		return
	}
	state, _ := textOf(obj["state"])
	country, _ := textOf(obj["country"])
	var oldLat, oldLon float64
	var hadOld bool
	if current, err := a.Config.Load(); err == nil {
		old := current.Get("modules").Get("weather").Get("location")
		if old != nil {
			oldLat, _ = old.Get("latitude").Float()
			oldLon, _ = old.Get("longitude").Float()
			hadOld = oldLat != 0 && oldLon != 0
		}
	}
	updatedAt := a.now().UTC().Format(time.RFC3339)
	err = a.Config.Update(func(current *jsonx.Node) (*jsonx.Node, error) {
		if current == nil || !current.IsObject() {
			current = jsonx.Object()
		}
		modules := current.Child("modules")
		weatherNode := modules.Get("weather")
		if weatherNode == nil || !weatherNode.IsObject() {
			weatherNode = jsonx.Object()
			weatherNode.Set("enabled", jsonx.BoolNode(true))
			weatherNode.Set("tile", jsonx.StringNode("small-2"))
			weatherNode.Set("units", jsonx.StringNode("imperial"))
			cache := jsonx.Object()
			cache.Set("ttlMinutes", jsonx.Int(60))
			weatherNode.Set("cache", cache)
			modules.Set("weather", weatherNode)
		}
		loc := jsonx.Object()
		loc.Set("latitude", jsonx.Number(lat))
		loc.Set("longitude", jsonx.Number(lon))
		loc.Set("city", jsonx.StringNode(city))
		loc.Set("state", jsonx.StringNode(state))
		loc.Set("country", jsonx.StringNode(country))
		loc.Set("lastUpdated", jsonx.StringNode(updatedAt))
		weatherNode.Set("location", loc)
		return current, nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save weather location", "Failed to save weather location")
		return
	}
	if hadOld {
		weather.ClearLocation(weather.CachePath(a.DataDir), oldLat, oldLon)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"location": map[string]any{
			"latitude": lat, "longitude": lon, "city": city, "state": state,
			"country": country, "lastUpdated": updatedAt,
		},
	})
}

func (a *App) postWeatherGeocode(w http.ResponseWriter, r *http.Request) {
	body, err := readValue(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Geocoding failed", "Geocoding failed")
		return
	}
	obj, ok := asMap(body)
	if !ok {
		writeError(w, http.StatusBadRequest, "Either address (for forward geocoding) or latitude/longitude (for reverse geocoding) is required", "Either address (for forward geocoding) or latitude/longitude (for reverse geocoding) is required")
		return
	}
	cfg, err := a.Config.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Geocoding failed", "Geocoding failed")
		return
	}
	apiKey, _ := cfg.Get("google").Get("apiKey").String()
	if apiKey == "" {
		writeError(w, http.StatusInternalServerError, "Google API key not configured", "Google API key not configured")
		return
	}
	_, hasLat := obj["latitude"]
	_, hasLon := obj["longitude"]
	_, hasAddress := obj["address"]
	if hasLat && hasLon {
		lat, latOK := numberOf(obj["latitude"])
		lon, lonOK := numberOf(obj["longitude"])
		if !latOK || !lonOK {
			writeError(w, http.StatusBadRequest, "latitude and longitude must be numbers", "latitude and longitude must be numbers")
			return
		}
		if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			writeError(w, http.StatusBadRequest, "Invalid coordinates", "Invalid coordinates")
			return
		}
		result, err := geocode.Reverse(r.Context(), a.HTTP, lat, lon, apiKey)
		if err != nil || result == nil {
			writeError(w, http.StatusNotFound, "Could not geocode the provided coordinates", "Could not geocode the provided coordinates")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"success": true, "type": "reverse", "latitude": lat, "longitude": lon,
			"city": deref(result.City), "state": deref(result.Region), "country": deref(result.Country),
			"formattedAddress": deref(result.FormattedAddress),
		})
		return
	}
	if !hasAddress {
		writeError(w, http.StatusBadRequest, "Either address (for forward geocoding) or latitude/longitude (for reverse geocoding) is required", "Either address (for forward geocoding) or latitude/longitude (for reverse geocoding) is required")
		return
	}
	address, addrOK := textOf(obj["address"])
	if !addrOK || strings.TrimSpace(address) == "" {
		writeError(w, http.StatusBadRequest, "address is required and must be a non-empty string", "address is required and must be a non-empty string")
		return
	}
	lat, lon, place, formatted, err := geocode.Forward(r.Context(), a.HTTP, strings.TrimSpace(address), apiKey)
	if geocode.IsZero(err) {
		writeError(w, http.StatusNotFound, "No results found for the provided address", "No results found for the provided address")
		return
	}
	if err != nil {
		if strings.Contains(err.Error(), "HTTP") {
			writeError(w, http.StatusBadGateway, "Failed to contact Google Geocoding API", "Failed to contact Google Geocoding API")
			return
		}
		writeError(w, http.StatusBadGateway, "Geocoding failed: "+trimStatus(err), "Geocoding failed: "+trimStatus(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true, "type": "forward", "latitude": lat, "longitude": lon,
		"city": deref(place.City), "state": deref(place.Region), "country": deref(place.Country),
		"formattedAddress": formatted,
	})
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func trimStatus(err error) string {
	msg := err.Error()
	if i := strings.LastIndex(msg, ": "); i >= 0 {
		return msg[i+2:]
	}
	return msg
}
