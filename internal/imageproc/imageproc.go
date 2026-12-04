// Package imageproc turns slideshow uploads into thumbnails.
// Thumbnails are JPEG, quality 80, fit inside 400×400 without enlargement,
// after EXIF orientation is applied. They are not byte-identical to sharp.
package imageproc

import (
	"bytes"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

const (
	thumbMax    = 400
	jpegQuality = 80
)

// Metadata is what an upload stores for one image.
// Width and height are the display size, swapped when EXIF orientation is 5–8.
type Metadata struct {
	Width       int
	Height      int
	Orientation string
	DateTaken   *string
	Latitude    *float64
	Longitude   *float64
}

// Orientation classifies a display size the way the Node helper does.
func Orientation(width, height int) string {
	if height == 0 {
		if width == 0 {
			return "square"
		}
		return "landscape"
	}
	ratio := float64(width) / float64(height)
	if ratio > 1.1 {
		return "landscape"
	}
	if ratio < 0.9 {
		return "portrait"
	}
	return "square"
}

// AllowedExtension reports a slideshow suffix, including the dot, in lower case.
func AllowedExtension(ext string) bool {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return true
	default:
		return false
	}
}

// ValidMagic checks the same leading bytes as the Node upload.
func ValidMagic(data []byte, ext string) bool {
	ext = strings.ToLower(ext)
	if len(data) < 8 {
		return false
	}
	switch ext {
	case ".jpg", ".jpeg":
		return data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF
	case ".png":
		return data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47
	case ".gif":
		return data[0] == 'G' && data[1] == 'I' && data[2] == 'F'
	case ".webp":
		if len(data) < 12 {
			return false
		}
		return data[0] == 'R' && data[1] == 'I' && data[2] == 'F' && data[3] == 'F' &&
			data[8] == 'W' && data[9] == 'E' && data[10] == 'B' && data[11] == 'P'
	default:
		return false
	}
}

// Process decodes an image, applies EXIF orientation, and encodes a JPEG thumbnail.
// loc is the zone for EXIF date strings. Nil means time.Local.
func Process(data []byte, ext string, loc *time.Location) (Metadata, []byte, error) {
	ext = strings.ToLower(ext)
	img, err := decode(data, ext)
	if err != nil {
		return Metadata{}, nil, err
	}
	header := readEXIF(data)
	oriented := applyOrientation(img, orientationOf(header))
	b := oriented.Bounds()
	w, h := b.Dx(), b.Dy()
	meta := Metadata{
		Width:       w,
		Height:      h,
		Orientation: Orientation(w, h),
		DateTaken:   dateOf(header, loc),
	}
	if lat, lon, ok := gpsOf(header); ok {
		meta.Latitude = &lat
		meta.Longitude = &lon
	}
	out := resize(oriented, w, h)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return Metadata{}, nil, err
	}
	return meta, buf.Bytes(), nil
}

func decode(data []byte, ext string) (image.Image, error) {
	r := bytes.NewReader(data)
	switch ext {
	case ".jpg", ".jpeg":
		return jpeg.Decode(r)
	case ".png":
		return png.Decode(r)
	case ".gif":
		return gif.Decode(r)
	case ".webp":
		return webp.Decode(r)
	default:
		return nil, fmt.Errorf("unsupported image type %s", ext)
	}
}

func resize(src image.Image, w, h int) image.Image {
	nw, nh := fit(w, h, thumbMax)
	if nw == w && nh == h {
		return src
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Over, nil)
	return dst
}

func fit(w, h, max int) (int, int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if w <= max && h <= max {
		return w, h
	}
	scale := float64(max) / float64(w)
	if hs := float64(max) / float64(h); hs < scale {
		scale = hs
	}
	nw := int(math.Round(float64(w) * scale))
	nh := int(math.Round(float64(h) * scale))
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	if nw > max {
		nw = max
	}
	if nh > max {
		nh = max
	}
	return nw, nh
}

func applyOrientation(src image.Image, o int) image.Image {
	if o < 2 || o > 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.At(b.Min.X+x, b.Min.Y+y)
			var dx, dy int
			switch o {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			default:
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, c)
		}
	}
	return dst
}

func readEXIF(data []byte) *exif.Exif {
	if x := decodeEXIF(bytes.NewReader(data)); x != nil {
		return x
	}
	if i := bytes.Index(data, []byte("Exif\x00\x00")); i >= 0 {
		if x := decodeEXIF(bytes.NewReader(data[i:])); x != nil {
			return x
		}
	}
	for _, sig := range [][]byte{[]byte("II*\x00"), []byte("MM\x00*")} {
		start := 0
		for start < len(data) {
			j := bytes.Index(data[start:], sig)
			if j < 0 {
				break
			}
			if x := decodeEXIF(bytes.NewReader(data[start+j:])); x != nil {
				return x
			}
			start += j + 1
		}
	}
	return nil
}

func decodeEXIF(r io.Reader) *exif.Exif {
	x, _ := exif.Decode(r)
	return x
}

func orientationOf(x *exif.Exif) int {
	if x == nil {
		return 1
	}
	tag, err := x.Get(exif.Orientation)
	if err != nil {
		return 1
	}
	v, err := tag.Int(0)
	if err != nil || v < 1 || v > 8 {
		return 1
	}
	return v
}

func dateOf(x *exif.Exif, loc *time.Location) *string {
	if x == nil {
		return nil
	}
	if loc == nil {
		loc = time.Local
	}
	for _, name := range []exif.FieldName{exif.DateTimeOriginal, exif.DateTime} {
		tag, err := x.Get(name)
		if err != nil {
			continue
		}
		s, err := tag.StringVal()
		if err != nil || strings.TrimSpace(s) == "" {
			continue
		}
		formatted := formatExifDate(s, loc)
		if formatted != "" {
			return &formatted
		}
	}
	return nil
}

func formatExifDate(s string, loc *time.Location) string {
	s = strings.TrimSpace(strings.TrimRight(s, "\x00"))
	if s == "" {
		return ""
	}
	if loc == nil {
		loc = time.Local
	}
	normalized := s
	if len(s) >= 10 && s[4] == ':' && s[7] == ':' {
		normalized = s[:4] + "-" + s[5:7] + "-" + s[8:]
	}
	normalized = strings.TrimSpace(normalized)
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04:05.000",
		"2006-01-02T15:04:05",
		time.RFC3339,
		time.RFC3339Nano,
	}
	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, normalized, loc)
		if err == nil {
			return t.UTC().Format("2006-01-02T15:04:05.000Z")
		}
	}
	return ""
}

func gpsOf(x *exif.Exif) (float64, float64, bool) {
	if x == nil {
		return 0, 0, false
	}
	lat, lon, err := x.LatLong()
	if err != nil {
		return 0, 0, false
	}
	return lat, lon, true
}

// SanitizeFilename replaces the characters the Node upload replaces, and
// stops the name from starting with a dot.
func SanitizeFilename(filename string) string {
	sanitized := strings.NewReplacer(
		"/", "_", `\`, "_", ":", "_", "*", "_", "?", "_", `"`, "_", "<", "_", ">", "_", "|", "_",
	).Replace(filename)
	if strings.HasPrefix(sanitized, ".") {
		sanitized = "_" + sanitized[1:]
	}
	return sanitized
}

// UniqueFilename appends _N before the extension while the name is taken.
// A stat error counts as free, matching the Node access check.
func UniqueFilename(dir, filename string) string {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	name := filename
	for n := 1; n < 100000; n++ {
		_, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			return name
		}
		name = fmt.Sprintf("%s_%d%s", base, n, ext)
	}
	return name
}

// WriteThumbnail stores JPEG bytes under the original filename.
func WriteThumbnail(dir, name string, jpg []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, name), jpg)
}

func writeAtomic(dest string, data []byte) error {
	tmp := filepath.Join(filepath.Dir(dest), "."+filepath.Base(dest)+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// RebuildResult counts thumbnails created and ones already present.
type RebuildResult struct {
	Created int
	Skipped int
	Errors  []string
}

// Rebuild writes a JPEG thumbnail for each top-level slideshow file that
// does not already have one. Existing thumbnail bytes and names are not touched.
func Rebuild(dir string) (RebuildResult, error) {
	var res RebuildResult
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, err
	}
	thumbDir := filepath.Join(dir, ".thumbnails")
	if err := os.MkdirAll(thumbDir, 0o755); err != nil {
		return res, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return res, err
	}
	for _, ent := range entries {
		name := ent.Name()
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		full := filepath.Join(dir, name)
		st, err := os.Stat(full)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		if !AllowedExtension(ext) {
			continue
		}
		dest := filepath.Join(thumbDir, name)
		if existing, err := os.Stat(dest); err == nil && !existing.IsDir() {
			res.Skipped++
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil {
			res.Errors = append(res.Errors, name+": Failed to process - "+err.Error())
			continue
		}
		if !ValidMagic(data, ext) {
			res.Errors = append(res.Errors, name+": File does not appear to be a valid image")
			continue
		}
		_, jpg, err := Process(data, ext, time.Local)
		if err != nil {
			res.Errors = append(res.Errors, name+": Failed to process - "+err.Error())
			continue
		}
		if err := WriteThumbnail(thumbDir, name, jpg); err != nil {
			res.Errors = append(res.Errors, name+": Failed to process - "+err.Error())
			continue
		}
		res.Created++
	}
	return res, nil
}
