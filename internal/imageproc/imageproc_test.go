package imageproc

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hglattergotz/glance-go/internal/testjpeg"
)

func TestOrientationPixels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	src.Set(3, 0, color.RGBA{0, 0, 255, 255})
	src.Set(0, 1, color.RGBA{0, 255, 0, 255})
	src.Set(3, 1, color.RGBA{255, 255, 255, 255})
	dst := applyOrientation(src, 6)
	if dst.Bounds().Dx() != 2 || dst.Bounds().Dy() != 4 {
		t.Fatalf("%v", dst.Bounds())
	}
	if !closeColor(dst.At(1, 0), 255, 0, 0) || !closeColor(dst.At(1, 3), 0, 0, 255) || !closeColor(dst.At(0, 0), 0, 255, 0) {
		t.Fatal("rotation 6")
	}
	if Orientation(111, 100) != "landscape" || Orientation(110, 100) != "square" || Orientation(89, 100) != "portrait" || Orientation(90, 100) != "square" {
		t.Fatal("ratios")
	}
}

func TestFitAndThumbnail(t *testing.T) {
	wide := pngBytes(800, 100)
	meta, thumb, err := Process(wide, ".png", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Width != 800 || meta.Height != 100 || meta.Orientation != "landscape" || meta.DateTaken != nil || meta.Latitude != nil {
		t.Fatalf("%+v", meta)
	}
	if thumb[0] != 0xFF || thumb[1] != 0xD8 {
		t.Fatal("not jpeg")
	}
	img, err := jpeg.Decode(bytes.NewReader(thumb))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 400 || img.Bounds().Dy() != 50 {
		t.Fatalf("%v", img.Bounds())
	}
	small := pngBytes(10, 8)
	meta, thumb, err = Process(small, ".PNG", time.UTC)
	if err != nil || meta.Width != 10 || meta.Height != 8 {
		t.Fatalf("%+v %v", meta, err)
	}
	img, err = jpeg.Decode(bytes.NewReader(thumb))
	if err != nil || img.Bounds().Dx() != 10 || img.Bounds().Dy() != 8 {
		t.Fatalf("%v %v", img.Bounds(), err)
	}
	g := gifBytes(30, 10)
	meta, thumb, err = Process(g, ".gif", time.UTC)
	if err != nil || meta.Orientation != "landscape" || thumb[0] != 0xFF {
		t.Fatalf("%+v %v", meta, err)
	}
}

func TestEXIF(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	data := testjpeg.JPEG(8, 4, 6, 0x9003, "2024:01:15 12:00:00", true)
	meta, thumb, err := Process(data, ".jpg", loc)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Width != 4 || meta.Height != 8 || meta.Orientation != "portrait" {
		t.Fatalf("%+v", meta)
	}
	if meta.DateTaken == nil || *meta.DateTaken != "2024-01-15T17:00:00.000Z" {
		t.Fatalf("date %v", meta.DateTaken)
	}
	if meta.Latitude == nil || meta.Longitude == nil || *meta.Latitude != 40 || *meta.Longitude != -74 {
		t.Fatalf("gps %v %v", meta.Latitude, meta.Longitude)
	}
	img, err := jpeg.Decode(bytes.NewReader(thumb))
	if err != nil || img.Bounds().Dx() != 4 || img.Bounds().Dy() != 8 {
		t.Fatalf("%v %v", img.Bounds(), err)
	}
	fallback := testjpeg.JPEG(8, 4, 1, 0x0132, "2024:06:01 00:30:00", false)
	meta, _, err = Process(fallback, ".jpeg", time.UTC)
	if err != nil || meta.Width != 8 || meta.Orientation != "landscape" || meta.Latitude != nil {
		t.Fatalf("%+v %v", meta, err)
	}
	if meta.DateTaken == nil || *meta.DateTaken != "2024-06-01T00:30:00.000Z" {
		t.Fatalf("fallback %v", meta.DateTaken)
	}
	raw := pngBytes(8, 4)
	i := bytes.Index(data, []byte("Exif\x00\x00"))
	if i < 0 {
		t.Fatal("no exif")
	}
	with := append(append([]byte{}, raw...), data[i:]...)
	meta, _, err = Process(with, ".png", loc)
	if err != nil || meta.Width != 4 || meta.Height != 8 || meta.DateTaken == nil || *meta.DateTaken != "2024-01-15T17:00:00.000Z" {
		t.Fatalf("png exif %+v %v", meta, err)
	}
}

func TestNamesAndRebuild(t *testing.T) {
	if SanitizeFilename(`a/b:c.png`) != "a_b_c.png" || SanitizeFilename(".secret.png") != "_secret.png" {
		t.Fatal(SanitizeFilename(`a/b:c.png`), SanitizeFilename(".secret.png"))
	}
	dir := t.TempDir()
	if UniqueFilename(dir, "photo.png") != "photo.png" {
		t.Fatal("first")
	}
	if err := os.WriteFile(filepath.Join(dir, "photo.png"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if UniqueFilename(dir, "photo.png") != "photo_1.png" {
		t.Fatal(UniqueFilename(dir, "photo.png"))
	}
	slide := t.TempDir()
	if err := os.MkdirAll(filepath.Join(slide, ".thumbnails"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, "a.png"), pngBytes(20, 10), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, ".thumbnails", "a.png"), []byte("KEEP"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, "b.png"), pngBytes(20, 10), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, "bad.jpg"), []byte("not-a-jpeg-file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, "notes.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(slide, "old_images"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, "old_images", "c.png"), pngBytes(4, 4), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slide, ".hidden.png"), pngBytes(4, 4), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Rebuild(slide)
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 1 || res.Skipped != 1 || len(res.Errors) != 1 || !bytes.Contains([]byte(res.Errors[0]), []byte("bad.jpg")) {
		t.Fatalf("%+v", res)
	}
	kept, err := os.ReadFile(filepath.Join(slide, ".thumbnails", "a.png"))
	if err != nil || string(kept) != "KEEP" {
		t.Fatalf("kept %q %v", kept, err)
	}
	made, err := os.ReadFile(filepath.Join(slide, ".thumbnails", "b.png"))
	if err != nil || len(made) < 2 || made[0] != 0xFF || made[1] != 0xD8 {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(slide, ".thumbnails", "c.png")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(slide, ".thumbnails", ".hidden.png")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	again, err := Rebuild(slide)
	if err != nil || again.Created != 0 || again.Skipped != 2 || len(again.Errors) != 1 {
		t.Fatalf("%+v %v", again, err)
	}
}

func TestMagic(t *testing.T) {
	if !ValidMagic(pngBytes(2, 2), ".png") || ValidMagic([]byte("hello!!"), ".jpg") || ValidMagic([]byte{0xFF, 0xD8}, ".jpg") {
		t.Fatal("magic")
	}
	webp := append([]byte("RIFF"), 0, 0, 0, 0, 'W', 'E', 'B', 'P', 0)
	if !ValidMagic(webp, ".webp") {
		t.Fatal("webp magic")
	}
	if _, _, err := Process(webp, ".webp", time.UTC); err == nil {
		t.Fatal("expected decode error")
	}
}

func pngBytes(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{10, 20, 30, 255})
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func gifBytes(w, h int) []byte {
	pal := color.Palette{color.White, color.Black}
	img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	var buf bytes.Buffer
	_ = gif.Encode(&buf, img, nil)
	return buf.Bytes()
}

func closeColor(c color.Color, r, g, b uint8) bool {
	rr, gg, bb, _ := c.RGBA()
	return uint8(rr>>8) == r && uint8(gg>>8) == g && uint8(bb>>8) == b
}
