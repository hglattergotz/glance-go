package geocode

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestForwardAndReverseEdges(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Query().Get("address") == "nowhere" || r.URL.Query().Get("latlng") == "0,0":
			_, _ = w.Write([]byte(`{"status":"ZERO_RESULTS","results":[]}`))
		case r.URL.Query().Get("address") == "down":
			w.WriteHeader(http.StatusBadGateway)
		case r.URL.Query().Get("address") == "denied":
			_, _ = w.Write([]byte(`{"status":"REQUEST_DENIED","results":[]}`))
		case r.URL.Query().Get("address") == "junk":
			_, _ = w.Write([]byte(`{`))
		case r.URL.Query().Get("address") == "empty-ok":
			_, _ = w.Write([]byte(`{"status":"OK","results":[]}`))
		default:
			if r.URL.Query().Get("key") == "" {
				t.Errorf("missing key %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"status":"OK","results":[{"formatted_address":"Asheville, NC, USA","address_components":[
				{"long_name":"Asheville","short_name":"Asheville","types":["locality"]},
				{"long_name":"North Carolina","short_name":"NC","types":["administrative_area_level_1"]},
				{"long_name":"United States","short_name":"US","types":["country"]}
			],"geometry":{"location":{"lat":35.6,"lng":-82.55}}}]}`))
		}
	}))
	t.Cleanup(srv.Close)
	client := pinClient(srv)

	if _, err := Reverse(context.Background(), client, 1, 2, ""); err == nil || !strings.Contains(err.Error(), "api key") {
		t.Fatalf("reverse key %v", err)
	}
	if _, _, _, _, err := Forward(context.Background(), client, "Asheville", ""); err == nil || !strings.Contains(err.Error(), "api key") {
		t.Fatalf("forward key %v", err)
	}

	lat, lon, place, formatted, err := Forward(context.Background(), client, "Asheville NC", "key")
	if err != nil {
		t.Fatal(err)
	}
	if lat != 35.6 || lon != -82.55 || formatted != "Asheville, NC, USA" || deref(place.City) != "Asheville" || deref(place.RegionShort) != "NC" || deref(place.Country) != "United States" {
		t.Fatalf("place %v %v %q %+v", lat, lon, formatted, place)
	}

	_, _, _, _, err = Forward(context.Background(), client, "nowhere", "key")
	if !IsZero(err) {
		t.Fatalf("zero %v", err)
	}
	_, _, _, _, err = Forward(context.Background(), client, "empty-ok", "key")
	if !IsZero(err) {
		t.Fatalf("empty ok %v", err)
	}
	_, _, _, _, err = Forward(context.Background(), client, "down", "key")
	if err == nil || !strings.Contains(err.Error(), "HTTP 502") || IsZero(err) {
		t.Fatalf("http %v", err)
	}
	_, _, _, _, err = Forward(context.Background(), client, "denied", "key")
	if err == nil || !strings.Contains(err.Error(), "REQUEST_DENIED") || IsZero(err) {
		t.Fatalf("denied %v", err)
	}
	_, _, _, _, err = Forward(context.Background(), client, "junk", "key")
	if err == nil {
		t.Fatal("bad json was accepted")
	}

	got, err := Reverse(context.Background(), client, 0, 0, "key")
	if err != nil || got == nil || got.City != nil || got.FormattedAddress != nil {
		t.Fatalf("reverse zero %+v %v", got, err)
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
