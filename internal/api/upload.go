package api

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hglattergotz/glance-go/internal/geocode"
	"github.com/hglattergotz/glance-go/internal/imageproc"
	"github.com/hglattergotz/glance-go/internal/photos"
)

const (
	slideMaxBytes = 50 << 20
	slideTypes    = ".jpg, .jpeg, .png, .gif, .webp"
)

type uploadedPhoto struct {
	Filename    string  `json:"filename"`
	Orientation string  `json:"orientation"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	DateTaken   *string `json:"dateTaken"`
	City        *string `json:"city"`
	Region      *string `json:"region"`
	Country     *string `json:"country"`
}

func (a *App) uploadSlideshow(w http.ResponseWriter, r *http.Request) {
	db, ok := a.requireDB(w)
	if !ok {
		return
	}
	if err := os.MkdirAll(a.slideshowDir(), 0o755); err != nil || os.MkdirAll(a.thumbDir(), 0o755) != nil {
		writeError(w, http.StatusInternalServerError, "Failed to upload images", "Failed to upload images")
		return
	}
	parts, err := readForm(r)
	if err != nil && !errors.Is(err, http.ErrNotMultipart) {
		writeError(w, http.StatusInternalServerError, "Failed to upload images", "Failed to upload images")
		return
	}
	if len(parts) == 0 {
		writeH3Error(w, http.StatusBadRequest, "No files provided")
		return
	}
	key := ""
	if a.Config != nil {
		key, _ = a.Config.Get().Get("google").Get("apiKey").String()
	}
	client := a.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	uploaded := make([]uploadedPhoto, 0)
	var errs []string
	for _, part := range parts {
		if part.filename == "" {
			continue
		}
		original := part.filename
		ext := strings.ToLower(filepath.Ext(original))
		if !imageproc.AllowedExtension(ext) {
			errs = append(errs, original+": Invalid file type. Allowed: "+slideTypes)
			continue
		}
		if part.size > slideMaxBytes {
			errs = append(errs, original+": File too large. Maximum size: 50MB")
			continue
		}
		if !imageproc.ValidMagic(part.data, ext) {
			errs = append(errs, original+": File does not appear to be a valid image")
			continue
		}
		unique := imageproc.UniqueFilename(a.slideshowDir(), imageproc.SanitizeFilename(original))
		filePath := filepath.Join(a.slideshowDir(), unique)
		if !inside(a.slideshowDir(), filePath) {
			errs = append(errs, original+": Failed to process - invalid filename")
			continue
		}
		meta, jpg, err := imageproc.Process(part.data, ext, time.Local)
		if err != nil {
			errs = append(errs, original+": Failed to process - "+err.Error())
			continue
		}
		if err := os.WriteFile(filePath, part.data, 0o644); err != nil {
			errs = append(errs, original+": Failed to process - "+err.Error())
			continue
		}
		if err := imageproc.WriteThumbnail(a.thumbDir(), unique, jpg); err != nil {
			_ = os.Remove(filePath)
			errs = append(errs, original+": Failed to process - "+err.Error())
			continue
		}
		record := photos.Record{
			Filename:      unique,
			Orientation:   meta.Orientation,
			Width:         meta.Width,
			Height:        meta.Height,
			DateTaken:     meta.DateTaken,
			Latitude:      meta.Latitude,
			Longitude:     meta.Longitude,
			GeocodeStatus: "no_gps",
		}
		if meta.Latitude != nil && meta.Longitude != nil {
			record.GeocodeStatus = "pending"
			if key != "" {
				result, gerr := geocode.Reverse(r.Context(), client, *meta.Latitude, *meta.Longitude, key)
				if gerr == nil && result != nil {
					record.GeocodeStatus = "success"
					record.City = result.City
					record.Region = result.Region
					record.RegionShort = result.RegionShort
					record.Country = result.Country
					record.FormattedAddress = result.FormattedAddress
				}
			}
		}
		if _, err := photos.Save(db, record); err != nil {
			_ = os.Remove(filePath)
			_ = os.Remove(filepath.Join(a.thumbDir(), unique))
			errs = append(errs, original+": Failed to process - "+err.Error())
			continue
		}
		uploaded = append(uploaded, uploadedPhoto{
			Filename:    unique,
			Orientation: meta.Orientation,
			Width:       meta.Width,
			Height:      meta.Height,
			DateTaken:   meta.DateTaken,
			City:        record.City,
			Region:      record.Region,
			Country:     record.Country,
		})
	}
	resp := map[string]any{
		"success":  true,
		"uploaded": uploaded,
		"count":    len(uploaded),
	}
	if len(errs) > 0 {
		resp["errors"] = errs
	}
	writeJSON(w, http.StatusOK, resp)
}
