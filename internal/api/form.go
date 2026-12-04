package api

import (
	"bytes"
	"io"
	"net/http"
)

type formPart struct {
	name     string
	filename string
	data     []byte
	size     int64
}

// readForm reads multipart parts in wire order.
// A part larger than 50MB is counted but not kept.
func readForm(r *http.Request) ([]formPart, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, err
	}
	const keep = 50 << 20
	var parts []formPart
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return parts, nil
		}
		if err != nil {
			return nil, err
		}
		name := part.FormName()
		filename := part.FileName()
		var buf bytes.Buffer
		n, err := io.CopyN(&buf, part, keep+1)
		if err != nil && err != io.EOF {
			part.Close()
			return nil, err
		}
		size := n
		var data []byte
		if n > keep {
			extra, derr := io.Copy(io.Discard, part)
			part.Close()
			if derr != nil {
				return nil, derr
			}
			size += extra
		} else {
			part.Close()
			data = append([]byte(nil), buf.Bytes()...)
		}
		parts = append(parts, formPart{name: name, filename: filename, data: data, size: size})
	}
}
