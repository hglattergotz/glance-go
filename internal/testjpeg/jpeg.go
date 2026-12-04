// Package testjpeg builds small JPEGs with an EXIF block for tests.
package testjpeg

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"sort"
)

// JPEG returns a JPEG of the given size whose EXIF orientation, date, and GPS
// are the values passed in. dateTag is 0 when there is no date. gps stores
// 40N, 74W.
func JPEG(width, height, orient int, dateTag uint16, date string, gps bool) []byte {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 220, G: 20, B: 20, A: 255})
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, img, &jpeg.Options{Quality: 90}); err != nil {
		panic(err)
	}
	tiff := tiffBlock(orient, dateTag, date, gps)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segLen := len(payload) + 2
	if segLen > 0xFFFF {
		panic("exif segment too large")
	}
	out := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte(segLen >> 8), byte(segLen)}
	out = append(out, payload...)
	body := raw.Bytes()
	out = append(out, body[2:]...)
	return out
}

type field struct {
	tag   uint16
	typ   uint16
	count uint32
	value []byte
	blob  []byte
}

func tiffBlock(orient int, dateTag uint16, date string, gps bool) []byte {
	var fields []field
	orientVal := make([]byte, 4)
	binary.LittleEndian.PutUint16(orientVal, uint16(orient))
	fields = append(fields, field{tag: 0x0112, typ: 3, count: 1, value: orientVal})
	if date != "" && dateTag != 0 {
		blob := append([]byte(date), 0)
		fields = append(fields, field{tag: dateTag, typ: 2, count: uint32(len(blob)), blob: blob})
	}
	if gps {
		fields = append(fields, field{tag: 0x8825, typ: 4, count: 1})
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].tag < fields[j].tag })
	ifdSize := 2 + len(fields)*12 + 4
	cursor := 8 + ifdSize
	for i := range fields {
		if len(fields[i].blob) == 0 {
			continue
		}
		fields[i].value = u32(uint32(cursor))
		cursor += len(fields[i].blob)
	}
	gpsAt := cursor
	if gps {
		for i := range fields {
			if fields[i].tag == 0x8825 {
				fields[i].value = u32(uint32(gpsAt))
			}
		}
	}
	buf := []byte{'I', 'I', '*', 0}
	buf = append(buf, u32(8)...)
	buf = appendU16(buf, uint16(len(fields)))
	for _, f := range fields {
		buf = appendU16(buf, f.tag)
		buf = appendU16(buf, f.typ)
		buf = append(buf, u32(f.count)...)
		val := make([]byte, 4)
		copy(val, f.value)
		buf = append(buf, val...)
	}
	buf = append(buf, u32(0)...)
	for _, f := range fields {
		buf = append(buf, f.blob...)
	}
	if gps {
		if len(buf) != gpsAt {
			panic("gps offset")
		}
		buf = append(buf, gpsIFD(gpsAt)...)
	}
	return buf
}

func gpsIFD(at int) []byte {
	// 4 entries: 2 + 48 + 4 = 54, then two rational triples.
	latAt := at + 54
	lonAt := latAt + 24
	var b []byte
	b = appendU16(b, 4)
	b = appendEntry(b, 1, 2, 2, []byte{'N', 0})
	b = appendEntry(b, 2, 5, 3, u32(uint32(latAt)))
	b = appendEntry(b, 3, 2, 2, []byte{'W', 0})
	b = appendEntry(b, 4, 5, 3, u32(uint32(lonAt)))
	b = append(b, u32(0)...)
	b = append(b, rationals(40, 0, 0)...)
	b = append(b, rationals(74, 0, 0)...)
	return b
}

func appendEntry(b []byte, tag, typ uint16, count uint32, value []byte) []byte {
	b = appendU16(b, tag)
	b = appendU16(b, typ)
	b = append(b, u32(count)...)
	val := make([]byte, 4)
	copy(val, value)
	return append(b, val...)
}

func rationals(deg, min, sec uint32) []byte {
	var b []byte
	for _, n := range []uint32{deg, min, sec} {
		b = append(b, u32(n)...)
		b = append(b, u32(1)...)
	}
	return b
}

func appendU16(b []byte, v uint16) []byte {
	return append(b, byte(v), byte(v>>8))
}

func u32(v uint32) []byte {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	return b[:]
}
