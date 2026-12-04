package photos

import (
	"database/sql"
	"net/url"
)

// Image is one slideshow list item.
type Image struct {
	Filename      string  `json:"filename"`
	Path          string  `json:"path"`
	ThumbnailPath string  `json:"thumbnailPath"`
	Orientation   string  `json:"orientation"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	DateTaken     *string `json:"dateTaken"`
	City          *string `json:"city"`
	Region        *string `json:"region"`
	RegionShort   *string `json:"regionShort"`
	Country       *string `json:"country"`
}

// ListNewest returns photos newest first (created_at DESC).
func ListNewest(db *sql.DB) ([]Image, error) {
	rows, err := db.Query(`SELECT filename, orientation, width, height, date_taken, city, region, region_short, country
		FROM photos ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Image
	for rows.Next() {
		var img Image
		var taken, city, region, regionShort, country sql.NullString
		if err := rows.Scan(&img.Filename, &img.Orientation, &img.Width, &img.Height, &taken, &city, &region, &regionShort, &country); err != nil {
			return nil, err
		}
		img.DateTaken = nullStr(taken)
		img.City = nullStr(city)
		img.Region = nullStr(region)
		img.RegionShort = nullStr(regionShort)
		img.Country = nullStr(country)
		enc := url.PathEscape(img.Filename)
		img.Path = "/api/slideshow/image/" + enc
		img.ThumbnailPath = "/api/slideshow/thumbnail/" + enc
		out = append(out, img)
	}
	if out == nil {
		out = []Image{}
	}
	return out, rows.Err()
}

func nullStr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

// NeedingGeocode is one photo the retry job should try.
type NeedingGeocode struct {
	ID        int
	Filename  string
	Latitude  float64
	Longitude float64
}

// FindNeedingGeocode returns pending or failed photos that have coordinates, oldest first.
func FindNeedingGeocode(db *sql.DB, limit int) ([]NeedingGeocode, error) {
	q := `SELECT id, filename, latitude, longitude FROM photos
		WHERE geocode_status IN ('pending', 'failed')
		AND latitude IS NOT NULL AND longitude IS NOT NULL
		ORDER BY created_at ASC`
	var rows *sql.Rows
	var err error
	if limit > 0 {
		q += ` LIMIT ?`
		rows, err = db.Query(q, limit)
	} else {
		rows, err = db.Query(q)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NeedingGeocode
	for rows.Next() {
		var p NeedingGeocode
		if err := rows.Scan(&p.ID, &p.Filename, &p.Latitude, &p.Longitude); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdateGeocode writes a reverse-geocode result.
// Nil place fields with status success are the ZERO_RESULTS case.
func UpdateGeocode(db *sql.DB, id int, city, region, regionShort, country, formatted *string, status string) error {
	_, err := db.Exec(`UPDATE photos SET city = ?, region = ?, region_short = ?, country = ?, formatted_address = ?, geocode_status = ? WHERE id = ?`,
		ptr(city), ptr(region), ptr(regionShort), ptr(country), ptr(formatted), status, id)
	return err
}

// UpdateStatus sets geocode_status only. Failed stays failed until a later success.
func UpdateStatus(db *sql.DB, id int, status string) error {
	_, err := db.Exec(`UPDATE photos SET geocode_status = ? WHERE id = ?`, status, id)
	return err
}

func ptr(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

// DeleteByFilename removes the row for a slideshow file.
func DeleteByFilename(db *sql.DB, filename string) error {
	_, err := db.Exec(`DELETE FROM photos WHERE filename = ?`, filename)
	return err
}

// Insert stores a photo row. geocodeStatus defaults to no_gps when empty.
func Insert(db *sql.DB, filename, orientation string, width, height int, lat, lon *float64, status string) (int, error) {
	if status == "" {
		status = "no_gps"
	}
	res, err := db.Exec(`INSERT INTO photos (filename, orientation, width, height, latitude, longitude, geocode_status)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, filename, orientation, width, height, floatPtr(lat), floatPtr(lon), status)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func floatPtr(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

// Record is a full photo row written by an upload.
type Record struct {
	Filename         string
	Orientation      string
	Width            int
	Height           int
	DateTaken        *string
	Latitude         *float64
	Longitude        *float64
	City             *string
	Region           *string
	RegionShort      *string
	Country          *string
	FormattedAddress *string
	GeocodeStatus    string
}

// Save inserts a photo, including the date and place fields Insert leaves empty.
func Save(db *sql.DB, p Record) (int, error) {
	status := p.GeocodeStatus
	if status == "" {
		status = "no_gps"
	}
	res, err := db.Exec(`INSERT INTO photos (
		filename, orientation, width, height, date_taken, latitude, longitude,
		city, region, region_short, country, formatted_address, geocode_status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Filename, p.Orientation, p.Width, p.Height, ptr(p.DateTaken),
		floatPtr(p.Latitude), floatPtr(p.Longitude),
		ptr(p.City), ptr(p.Region), ptr(p.RegionShort), ptr(p.Country), ptr(p.FormattedAddress),
		status)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

// Status returns geocode_status for a photo.
func Status(db *sql.DB, id int) (string, error) {
	var s string
	err := db.QueryRow(`SELECT geocode_status FROM photos WHERE id = ?`, id).Scan(&s)
	return s, err
}
