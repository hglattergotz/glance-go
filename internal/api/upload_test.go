package api

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hglattergotz/glance-go/internal/geocode"
	"github.com/hglattergotz/glance-go/internal/imageproc"
	"github.com/hglattergotz/glance-go/internal/testjpeg"
)

func TestSlideshowUpload(t *testing.T) {
	app := openApp(t)
	slide := filepath.Join(app.DataDir, "slideshow")
	thumb := filepath.Join(slide, ".thumbnails")
	if err := os.MkdirAll(thumb, 0o755); err != nil {
		t.Fatal(err)
	}
	original := pngBytes(20, 10)
	if err := os.WriteFile(filepath.Join(slide, "keep.png"), original, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(thumb, "keep.png"), []byte("KEEP"), 0o644); err != nil {
		t.Fatal(err)
	}
	photo := pngBytes(30, 10)
	rec := postMultipart(app, "/api/slideshow/upload",
		filePart("files", "photo.png", photo),
		filePart("files", "a:b.png", photo),
		filePart("files", "notes.txt", []byte("hello")),
		filePart("files", "bad.jpg", []byte("not-a-jpeg-file")),
	)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"success":true`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"filename":"photo.png"`) || !strings.Contains(body, `"filename":"a_b.png"`) || !strings.Contains(body, `"count":2`) {
		t.Fatalf("%s", body)
	}
	if !strings.Contains(body, "notes.txt: Invalid file type") || !strings.Contains(body, "bad.jpg: File does not appear to be a valid image") {
		t.Fatalf("%s", body)
	}
	saved, err := os.ReadFile(filepath.Join(slide, "photo.png"))
	if err != nil || !bytes.Equal(saved, photo) {
		t.Fatal(err)
	}
	made, err := os.ReadFile(filepath.Join(thumb, "photo.png"))
	if err != nil || len(made) < 2 || made[0] != 0xFF || made[1] != 0xD8 {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(made))
	if err != nil || img.Bounds().Dx() > 400 || img.Bounds().Dy() > 400 {
		t.Fatalf("%v %v", img, err)
	}
	kept, err := os.ReadFile(filepath.Join(thumb, "keep.png"))
	if err != nil || string(kept) != "KEEP" {
		t.Fatalf("kept %q %v", kept, err)
	}
	var status string
	if err := app.DB.QueryRow(`SELECT geocode_status FROM photos WHERE filename = 'photo.png'`).Scan(&status); err != nil || status != "no_gps" {
		t.Fatalf("%s %v", status, err)
	}
	rec = postMultipart(app, "/api/slideshow/upload", filePart("files", "photo.png", photo))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"filename":"photo_1.png"`) {
		t.Fatalf("unique %d %s", rec.Code, rec.Body.String())
	}
}

func TestSlideshowUploadEmptyAndPlain(t *testing.T) {
	app := openApp(t)
	rec := postMultipart(app, "/api/slideshow/upload")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"message":"No files provided"`) || !strings.Contains(rec.Body.String(), `"statusMessage":"Server Error"`) {
		t.Fatalf("empty %d %s", rec.Code, rec.Body.String())
	}
	rec = postMultipart(app, "/api/slideshow/upload", fieldPart("note", "hi"))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `"uploaded":[]`) || !strings.Contains(body, `"count":0`) || strings.Contains(body, `"errors"`) {
		t.Fatalf("fields %d %s", rec.Code, body)
	}
}

func TestSlideshowUploadGeocode(t *testing.T) {
	okBody := `{"status":"OK","results":[{"formatted_address":"Asheville, NC, USA","address_components":[{"long_name":"Asheville","short_name":"Asheville","types":["locality"]},{"long_name":"North Carolina","short_name":"NC","types":["administrative_area_level_1"]},{"long_name":"United States","short_name":"US","types":["country"]}]}]}`
	zeroBody := `{"status":"ZERO_RESULTS","results":[]}`
	var reply string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	old := geocode.Endpoint
	geocode.Endpoint = srv.URL
	t.Cleanup(func() { geocode.Endpoint = old })

	app := openApp(t)
	app.HTTP = srv.Client()
	writeConfig(t, app, `{"google":{"apiKey":"g-test"}}`)
	data := testjpeg.JPEG(8, 4, 6, 0x9003, "2024:01:15 12:00:00", true)
	meta, _, err := imageproc.Process(data, ".jpg", nil)
	if err != nil {
		t.Fatal(err)
	}
	reply = okBody
	rec := postMultipart(app, "/api/slideshow/upload", filePart("files", "gps.jpg", data))
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"city":"Asheville"`) || !strings.Contains(body, `"region":"North Carolina"`) || !strings.Contains(body, `"country":"United States"`) {
		t.Fatalf("%s", body)
	}
	if meta.DateTaken == nil || !strings.Contains(body, *meta.DateTaken) || !strings.Contains(body, `"orientation":"portrait"`) || !strings.Contains(body, `"width":4`) || !strings.Contains(body, `"height":8`) {
		t.Fatalf("meta %+v body %s", meta, body)
	}
	var status, city, region, short, country string
	if err := app.DB.QueryRow(`SELECT geocode_status, city, region, region_short, country FROM photos WHERE filename = 'gps.jpg'`).Scan(&status, &city, &region, &short, &country); err != nil {
		t.Fatal(err)
	}
	if status != "success" || city != "Asheville" || region != "North Carolina" || short != "NC" || country != "United States" {
		t.Fatalf("%s %s %s %s %s", status, city, region, short, country)
	}
	rec = call(app, http.MethodGet, "/api/slideshow/images", "")
	if !strings.Contains(rec.Body.String(), `"regionShort":"NC"`) {
		t.Fatalf("%s", rec.Body.String())
	}

	reply = zeroBody
	rec = postMultipart(app, "/api/slideshow/upload", filePart("files", "zero.jpg", data))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"city":null`) {
		t.Fatalf("zero %d %s", rec.Code, rec.Body.String())
	}
	if err := app.DB.QueryRow(`SELECT geocode_status FROM photos WHERE filename = 'zero.jpg'`).Scan(&status); err != nil || status != "success" {
		t.Fatalf("zero status %s %v", status, err)
	}

	plain := openApp(t)
	writeConfig(t, plain, `{}`)
	rec = postMultipart(plain, "/api/slideshow/upload", filePart("files", "nokey.jpg", data))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"city":null`) {
		t.Fatalf("nokey %d %s", rec.Code, rec.Body.String())
	}
	if err := plain.DB.QueryRow(`SELECT geocode_status FROM photos WHERE filename = 'nokey.jpg'`).Scan(&status); err != nil || status != "pending" {
		t.Fatalf("pending %s %v", status, err)
	}
}

func pngBytes(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

type formPiece struct {
	name     string
	filename string
	value    string
	data     []byte
}

func filePart(name, filename string, data []byte) formPiece {
	return formPiece{name: name, filename: filename, data: data}
}

func fieldPart(name, value string) formPiece {
	return formPiece{name: name, value: value}
}

func postMultipart(app *App, path string, parts ...formPiece) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, p := range parts {
		if p.filename == "" {
			_ = w.WriteField(p.name, p.value)
			continue
		}
		fw, err := w.CreateFormFile(p.name, p.filename)
		if err != nil {
			panic(err)
		}
		_, _ = fw.Write(p.data)
	}
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}
