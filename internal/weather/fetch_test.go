package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFetchNormalizesGooglePayload(t *testing.T) {
	var sawMetric, sawImperial bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("key") != "test-key" {
			t.Errorf("key %q", q.Get("key"))
		}
		switch q.Get("unitsSystem") {
		case "METRIC":
			sawMetric = true
		case "IMPERIAL":
			sawImperial = true
		default:
			t.Errorf("units %q", q.Get("unitsSystem"))
		}
		switch {
		case strings.Contains(r.URL.Path, "currentConditions"):
			_, _ = w.Write([]byte(currentPayload))
		case strings.Contains(r.URL.Path, "forecast/hours"):
			if q.Get("hours") != "24" {
				t.Errorf("hours %q", q.Get("hours"))
			}
			_, _ = w.Write([]byte(hourlyPayload))
		case strings.Contains(r.URL.Path, "forecast/days"):
			if q.Get("days") != "10" || q.Get("pageSize") != "10" {
				t.Errorf("days %q page %q", q.Get("days"), q.Get("pageSize"))
			}
			_, _ = w.Write([]byte(dailyPayload))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	now := time.Date(2026, 12, 4, 17, 0, 0, 0, time.UTC)
	client := pinClient(srv)

	got, err := Fetch(context.Background(), client, "test-key", 35.6, -82.5, "metric", now)
	if err != nil {
		t.Fatal(err)
	}
	if !sawMetric {
		t.Fatal("metric request was not sent")
	}
	if got.Units != "metric" || got.FetchedAt != now.Format(time.RFC3339) || got.Location.Latitude != 35.6 || got.Location.Longitude != -82.5 {
		t.Fatalf("envelope %+v", got)
	}
	if got.Current.Temperature != 73 || got.Current.FeelsLike != 70 || got.Current.Humidity != 40 || got.Current.DewPoint != 48 {
		t.Fatalf("current temps %+v", got.Current)
	}
	if got.Current.Timezone != "America/New_York" || !got.Current.IsDaytime || got.Current.WindDirection != "NE" || got.Current.WindSpeed != 8 || got.Current.WindDegrees != 45 {
		t.Fatalf("current wind %+v", got.Current)
	}
	if got.Current.PrecipChance != 20 || got.Current.PrecipType != "RAIN" || got.Current.Description != "Sunny" || got.Current.ConditionType != "CLEAR" || got.Current.UVIndex != 3 {
		t.Fatalf("current sky %+v", got.Current)
	}
	if got.Current.Visibility != 10.5 || got.Current.CloudCover != 15 || got.Current.IconURI != "https://example.test/clear" {
		t.Fatalf("current extra %+v", got.Current)
	}
	if len(got.Hourly) != 3 {
		t.Fatalf("hourly %d", len(got.Hourly))
	}
	if got.Hourly[0].Time != "2026-12-04T17:00:00Z" || got.Hourly[0].Temperature != 72 || !got.Hourly[0].IsDaytime || got.Hourly[0].Description != "Sunny" {
		t.Fatalf("hour0 %+v", got.Hourly[0])
	}
	if got.Hourly[1].Time != "2026-12-04T18:30:00" || got.Hourly[1].Description != "Unknown" || got.Hourly[1].WindDirection != "N" || got.Hourly[1].PrecipType != "NONE" {
		t.Fatalf("hour1 defaults %+v", got.Hourly[1])
	}
	if got.Hourly[2].Time != "" || got.Hourly[2].Temperature != 0 {
		t.Fatalf("hour2 %+v", got.Hourly[2])
	}
	if len(got.Daily) != 3 {
		t.Fatalf("daily %d", len(got.Daily))
	}
	if got.Daily[0].Date != "2026-12-04" || got.Daily[0].High != 75 || got.Daily[0].Low != 51 || got.Daily[0].Description != "Sunny" || got.Daily[0].UVIndex != 4 || got.Daily[0].Sunrise != "2026-12-04T12:15:00Z" || got.Daily[0].MoonPhase != "WANING_GIBBOUS" {
		t.Fatalf("day0 %+v", got.Daily[0])
	}
	if got.Daily[1].Date != "2026-12-05" || got.Daily[1].Description != "Cloudy" || got.Daily[1].ConditionType != "CLOUDY" || got.Daily[1].UVIndex != 1 {
		t.Fatalf("day1 %+v", got.Daily[1])
	}
	if got.Daily[2].Date != "2026-12-06" || got.Daily[2].Description != "Unknown" || got.Daily[2].High != 0 {
		t.Fatalf("day2 %+v", got.Daily[2])
	}
	if len(got.Alerts) != 0 {
		t.Fatalf("alerts %#v", got.Alerts)
	}

	_, err = Fetch(context.Background(), client, "test-key", 1, 2, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if !sawImperial {
		t.Fatal("empty units did not request imperial")
	}
}

func TestFetchRejectsUpstreamFailures(t *testing.T) {
	tests := []struct {
		name string
		body string
		code int
		path string
	}{
		{name: "current http", code: http.StatusInternalServerError, path: "currentConditions"},
		{name: "current json", body: "{", path: "currentConditions"},
		{name: "hourly http", code: http.StatusNotFound, path: "forecast/hours"},
		{name: "daily json", body: "[]", path: "forecast/days"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, tc.path) {
					if tc.code != 0 {
						w.WriteHeader(tc.code)
					}
					_, _ = w.Write([]byte(tc.body))
					return
				}
				_, _ = w.Write([]byte(`{}`))
			}))
			t.Cleanup(srv.Close)
			_, err := Fetch(context.Background(), pinClient(srv), "k", 1, 2, "imperial", time.Now())
			if err == nil {
				t.Fatal("expected an error")
			}
			if tc.code != 0 && !strings.Contains(err.Error(), "HTTP") {
				t.Fatalf("err %v", err)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	if _, err := Fetch(ctx, pinClient(srv), "k", 1, 2, "imperial", time.Now()); err == nil {
		t.Fatal("canceled context was accepted")
	}
}

func TestSparseCurrentUsesDefaults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	got, err := Fetch(context.Background(), pinClient(srv), "k", 1, 2, "imperial", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got.Current.Timezone != "UTC" || got.Current.WindDirection != "N" || got.Current.PrecipType != "NONE" || got.Current.Description != "Unknown" || got.Current.ConditionType != "UNKNOWN" {
		t.Fatalf("defaults %+v", got.Current)
	}
	if len(got.Hourly) != 0 || len(got.Daily) != 0 {
		t.Fatalf("lists %d %d", len(got.Hourly), len(got.Daily))
	}
}

func TestResponseShapesTheAPIBody(t *testing.T) {
	data := Normalized{
		Current: Current{
			Time: "2026-12-04T17:00:00Z", Timezone: "America/New_York", IsDaytime: true,
			Temperature: 70, FeelsLike: 68, Humidity: 40, UVIndex: 11, WindSpeed: 5, WindDirection: "NE",
			PrecipChance: 20, PrecipType: "RAIN", Description: "Sunny", ConditionType: "CLEAR",
		},
		Hourly: []Hourly{
			{Time: "now", Temperature: 70, ConditionType: "CLEAR", IsDaytime: true, PrecipType: "RAIN"},
			{Time: "later", Temperature: 60, ConditionType: "CLOUDY", IsDaytime: false, PrecipType: "SNOW"},
		},
		Daily: []Daily{
			{Date: "2026-12-04", High: 75, Low: 50, Description: "Sunny", ConditionType: "CLEAR", PrecipType: "RAIN", WindDirection: "NE", UVIndex: 3, Sunrise: "rise", Sunset: "set", MoonPhase: "FULL"},
		},
		Location:  LatLon{Latitude: 35.6, Longitude: -82.5},
		Units:     "imperial",
		FetchedAt: "2026-12-04T17:00:00Z",
	}
	body := Response(data, "Asheville", "NC", "US", "imperial", "12h")
	cur := body["current"].(map[string]any)
	if cur["temperature"] != 70 || cur["uvDescription"] != "Extreme" || cur["windArrow"] != WindArrow("NE") || cur["precipIcon"] != PrecipEmoji("RAIN") || cur["icon"] != Emoji("CLEAR", true) {
		t.Fatalf("current %#v", cur)
	}
	today := body["today"].(map[string]any)
	if today["high"] != 75 || today["low"] != 50 || today["description"] != "Sunny" || today["sunrise"] != "rise" {
		t.Fatalf("today %#v", today)
	}
	hourly := body["hourly"].([]any)
	if len(hourly) != 2 || hourly[0].(map[string]any)["isNow"] != true || hourly[1].(map[string]any)["isNow"] != false {
		t.Fatalf("hourly %#v", hourly)
	}
	if hourly[1].(map[string]any)["precipIcon"] != PrecipEmoji("SNOW") || hourly[1].(map[string]any)["icon"] != Emoji("CLOUDY", false) {
		t.Fatalf("hour1 %#v", hourly[1])
	}
	loc := body["location"].(map[string]any)
	if loc["city"] != "Asheville" || loc["displayName"] != "Asheville, NC" || loc["country"] != "US" {
		t.Fatalf("location %#v", loc)
	}
	units := body["units"].(map[string]any)
	if units["temperature"] != "°F" || units["speed"] != "mph" || units["system"] != "imperial" || body["timeFormat"] != "12h" || body["lastUpdated"] != data.FetchedAt {
		t.Fatalf("units %#v format %v", units, body["timeFormat"])
	}
	if len(body["alerts"].([]any)) != 0 {
		t.Fatal("nil alerts were not an empty list")
	}

	zeroDay := data
	zeroDay.Daily = []Daily{{High: 0, Low: 0, Description: ""}}
	zeroDay.Alerts = []any{"watch"}
	body = Response(zeroDay, "", "NC", "", "metric", "24h")
	today = body["today"].(map[string]any)
	if today["high"] != 70 || today["low"] != 70 || today["description"] != "Sunny" {
		t.Fatalf("fallback today %#v", today)
	}
	loc = body["location"].(map[string]any)
	if loc["city"] != "Unknown" || loc["displayName"] != "NC" {
		t.Fatalf("unknown city %#v", loc)
	}
	units = body["units"].(map[string]any)
	if units["temperature"] != "°C" || units["speed"] != "km/h" {
		t.Fatalf("metric %#v", units)
	}
	if body["alerts"].([]any)[0] != "watch" {
		t.Fatalf("alerts %#v", body["alerts"])
	}

	for _, tc := range []struct {
		kind string
		want string
	}{
		{"RAIN", "🌧️"},
		{"SNOW", "❄️"},
		{"MIXED", "🌨️"},
		{"NONE", ""},
		{"", ""},
	} {
		if got := PrecipEmoji(tc.kind); got != tc.want {
			t.Errorf("PrecipEmoji(%q) = %q", tc.kind, got)
		}
	}
	if Emoji("CLEAR", true) == Emoji("CLEAR", false) || Emoji("NOPE", false) != "🌙" {
		t.Fatal("emoji day and night")
	}
}

func TestCacheFileEdges(t *testing.T) {
	dir := t.TempDir()
	path := CachePath(dir)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	if _, ok := GetCached(path, 40.71, -74.01, "imperial", now); ok {
		t.Fatal("missing cache was a hit")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := GetCached(path, 40.71, -74.01, "imperial", now); ok {
		t.Fatal("corrupt cache was a hit")
	}
	data := Normalized{Units: "imperial", Current: Current{Temperature: 70}, Alerts: []any{}}
	SetCached(path, 40.7128, -74.006, "imperial", data, time.Hour, now)
	got, ok := GetCached(path, 40.7128, -74.006, "imperial", now)
	if !ok || got.Current.Temperature != 70 {
		t.Fatalf("cached %+v %v", got, ok)
	}
	if _, ok := GetCached(path, 40.7128, -74.006, "imperial", now.Add(time.Hour)); ok {
		t.Fatal("entry at the expiry instant was still live")
	}

	raw := []byte(`{"version":0,"entries":{"40.71,-74.01,imperial":{"data":{"units":"imperial","current":{"temperature":61}},"expiresAt":"not-a-time","locationKey":"40.71,-74.01,imperial"},"41.00,-73.00,metric":{"data":{"units":"metric"},"expiresAt":"2099-01-01T00:00:00Z","locationKey":"41.00,-73.00,metric"}}}`)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := GetCached(path, 40.7128, -74.006, "imperial", now); ok {
		t.Fatal("unparseable expiry was a hit")
	}
	ClearLocation(path, 40.7128, -74.006)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if strings.Contains(text, "40.71,-74.01") || !strings.Contains(text, "41.00,-73.00,metric") {
		t.Fatalf("clear %s", text)
	}
	ClearLocation(path, 10, 10)
	again, err := os.ReadFile(path)
	if err != nil || string(again) != text {
		t.Fatal("clear of an absent location rewrote the file")
	}
}

func pinClient(srv *httptest.Server) *http.Client {
	base, err := url.Parse(srv.URL)
	if err != nil {
		panic(err)
	}
	return &http.Client{Transport: rewriteTransport{base: base, next: srv.Client().Transport}}
}

type rewriteTransport struct {
	base *url.URL
	next http.RoundTripper
}

func (r rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	u := *clone.URL
	u.Scheme = r.base.Scheme
	u.Host = r.base.Host
	clone.URL = &u
	clone.Host = r.base.Host
	return r.next.RoundTrip(clone)
}

const currentPayload = `{
  "currentTime": "2026-12-04T17:00:00Z",
  "timeZone": {"id": "America/New_York"},
  "isDaytime": true,
  "temperature": {"degrees": 72.6},
  "feelsLikeTemperature": {"degrees": 70.2},
  "relativeHumidity": 40,
  "dewPoint": {"degrees": 48.4},
  "uvIndex": 3,
  "wind": {"speed": {"value": 8.4}, "direction": {"cardinal": "NE", "degrees": 45}},
  "precipitation": {"probability": {"percent": 20, "type": "RAIN"}},
  "cloudCover": 15,
  "visibility": {"distance": 10.5},
  "weatherCondition": {"description": {"text": "Sunny"}, "type": "CLEAR", "iconBaseUri": "https://example.test/clear"}
}`

const hourlyPayload = `{
  "forecastHours": [
    {
      "interval": {"startTime": "2026-12-04T17:00:00Z"},
      "temperature": {"degrees": 72.4},
      "isDaytime": true,
      "weatherCondition": {"description": {"text": "Sunny"}, "type": "CLEAR"}
    },
    {
      "displayDateTime": {"year": 2026, "month": 12, "day": 4, "hours": 18, "minutes": 30}
    },
    "skip"
  ]
}`

const dailyPayload = `{
  "forecastDays": [
    {
      "displayDate": {"year": 2026, "month": 12, "day": 4},
      "maxTemperature": {"degrees": 74.6},
      "minTemperature": {"degrees": 51.2},
      "daytimeForecast": {
        "uvIndex": 4,
        "weatherCondition": {"description": {"text": "Sunny"}, "type": "CLEAR"},
        "precipitation": {"probability": {"percent": 10, "type": "RAIN"}},
        "wind": {"speed": {"value": 6}, "direction": {"cardinal": "SW"}}
      },
      "sunEvents": {"sunriseTime": "2026-12-04T12:15:00Z", "sunsetTime": "2026-12-04T22:00:00Z"},
      "moonEvents": {"moonPhase": "WANING_GIBBOUS"}
    },
    {
      "interval": {"startTime": "2026-12-05T05:00:00Z"},
      "maxTemperature": {"degrees": 60},
      "minTemperature": {"degrees": 40},
      "nighttimeForecast": {
        "weatherCondition": {"description": {"text": "Cloudy"}, "type": "CLOUDY"},
        "uvIndex": 1
      }
    },
    {
      "interval": {"startTime": "2026-12-06"}
    }
  ]
}`
