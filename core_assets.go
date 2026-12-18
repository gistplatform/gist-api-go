package gist

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// UploadOptions controls optional multipart part headers for Assets.Upload.
type UploadOptions struct {
	Filename    string
	ContentType string
}

// Upload calls POST /assets with one buffered multipart file part and returns
// the unwrapped asset object. Paths are read once and closed by the SDK;
// caller-provided streams are read once and left open.
func (a *Assets) Upload(ctx context.Context, file any, opts ...UploadOptions) (map[string]any, error) {
	if file == nil || isNilValue(file) {
		return nil, &ArgumentError{Message: "file must be an IO or a path"}
	}
	data, defaultFilename, err := readUploadInput(file)
	if err != nil {
		return nil, err
	}
	filename := defaultFilename
	contentType := "application/octet-stream"
	for _, option := range opts {
		if option.Filename != "" {
			filename = option.Filename
		}
		if option.ContentType != "" {
			contentType = option.ContentType
		}
	}
	boundary, err := newMultipartBoundary()
	if err != nil {
		return nil, err
	}
	body := buildMultipartBody(boundary, filename, contentType, data)
	spec := requestSpec{
		method:         "POST",
		path:           "/assets",
		rawBody:        body,
		rawContentType: "multipart/form-data; boundary=" + boundary,
	}
	return a.transport.objectRequest(ctx, spec, "asset", true)
}

func readUploadInput(file any) ([]byte, string, error) {
	switch typed := file.(type) {
	case string:
		data, err := os.ReadFile(typed)
		if err != nil {
			return nil, "", fmt.Errorf("read file: %w", err)
		}
		return data, filepath.Base(typed), nil
	case io.Reader:
		filename := "upload"
		if namer, ok := typed.(interface{ Name() string }); ok {
			if name := namer.Name(); name != "" {
				filename = filepath.Base(name)
			}
		} else if pather, ok := typed.(interface{ Path() string }); ok {
			if path := pather.Path(); path != "" {
				filename = filepath.Base(path)
			}
		}
		data, err := io.ReadAll(typed)
		if err != nil {
			return nil, "", fmt.Errorf("read upload stream: %w", err)
		}
		return data, filename, nil
	default:
		return nil, "", &ArgumentError{Message: "file must be an IO or a path"}
	}
}

func newMultipartBoundary() (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("create multipart boundary: %w", err)
	}
	return "GistAPI-" + hex.EncodeToString(random), nil
}

func sanitizeFilename(filename string) string {
	replacer := strings.NewReplacer(
		"\r", "",
		"\n", "",
		`"`, "%22",
		`\`, "%5C",
	)
	return replacer.Replace(filename)
}

func sanitizeContentType(contentType string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(contentType)
}

func buildMultipartBody(boundary, filename, contentType string, data []byte) []byte {
	var body bytes.Buffer
	body.WriteString("--" + boundary + "\r\n")
	body.WriteString("Content-Disposition: form-data; name=\"file\"; filename=\"" + sanitizeFilename(filename) + "\"\r\n")
	body.WriteString("Content-Type: " + sanitizeContentType(contentType) + "\r\n\r\n")
	body.Write(data)
	body.WriteString("\r\n--" + boundary + "--\r\n")
	return body.Bytes()
}
