package testjpeg_test

import (
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/imageproc"
	"github.com/hglattergotz/glance-go/internal/testjpeg"
)

func TestJPEGMetadata(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		w, h     int
		orient   int
		dateTag  uint16
		date     string
		gps      bool
		zone     *time.Location
		wantW    int
		wantH    int
		wantDir  string
		wantDate string
		wantLat  bool
	}{
		{
			name: "zero size is clamped to one pixel",
			w:    0, h: 0, orient: 1, zone: time.UTC,
			wantW: 1, wantH: 1, wantDir: "square",
		},
		{
			name: "orientation swaps the decoded size and gps is signed",
			w:    8, h: 4, orient: 6, dateTag: 0x9003, date: "2024:01:15 12:00:00", gps: true, zone: loc,
			wantW: 4, wantH: 8, wantDir: "portrait", wantDate: "2024-01-15T17:00:00.000Z", wantLat: true,
		},
		{
			name: "date-time tag without gps",
			w:    3, h: 3, orient: 1, dateTag: 0x0132, date: "2024:06:01 00:30:00", zone: time.UTC,
			wantW: 3, wantH: 3, wantDir: "square", wantDate: "2024-06-01T00:30:00.000Z",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := testjpeg.JPEG(tc.w, tc.h, tc.orient, tc.dateTag, tc.date, tc.gps)
			meta, thumb, err := imageproc.Process(raw, ".jpg", tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			if meta.Width != tc.wantW || meta.Height != tc.wantH || meta.Orientation != tc.wantDir {
				t.Fatalf("meta %+v", meta)
			}
			if thumb == nil || thumb[0] != 0xFF || thumb[1] != 0xD8 {
				t.Fatal("thumbnail is not a jpeg")
			}
			if tc.wantDate == "" {
				if meta.DateTaken != nil {
					t.Fatalf("date %v", *meta.DateTaken)
				}
			} else if meta.DateTaken == nil || *meta.DateTaken != tc.wantDate {
				t.Fatalf("date %v", meta.DateTaken)
			}
			if tc.wantLat {
				if meta.Latitude == nil || meta.Longitude == nil || *meta.Latitude != 40 || *meta.Longitude != -74 {
					t.Fatalf("gps %v %v", meta.Latitude, meta.Longitude)
				}
			} else if meta.Latitude != nil || meta.Longitude != nil {
				t.Fatalf("unexpected gps %v %v", meta.Latitude, meta.Longitude)
			}
		})
	}
}
