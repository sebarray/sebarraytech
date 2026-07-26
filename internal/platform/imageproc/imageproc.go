package imageproc

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"
)

const (
	MaxOriginalBytes     int64 = 15 * 1024 * 1024
	MaxOptimizedLongSide       = 1600
	ContentTypeJPEG            = "image/jpeg"
	ContentTypePNG             = "image/png"
	ContentTypeWebP            = "image/webp"
)

var (
	ErrInvalidExtension = errors.New("invalid_image_extension")
	ErrInvalidImage     = errors.New("invalid_image")
	ErrInvalidSize      = errors.New("invalid_image_size")
	ErrInvalidType      = errors.New("invalid_image_type")
	ErrInvalidDimension = errors.New("invalid_image_dimension")
)

type ImageInfo struct {
	ContentType string
	Width       int
	Height      int
	SizeBytes   int64
}

func ValidateCandidate(filename string, sizeBytes int64) error {
	if sizeBytes <= 0 || sizeBytes > MaxOriginalBytes {
		return ErrInvalidSize
	}
	if !SupportedExtension(filename) {
		return ErrInvalidExtension
	}
	return nil
}

func ValidateOptimizedCandidate(contentType string, sizeBytes int64, width int, height int) error {
	if contentType != ContentTypeWebP {
		return ErrInvalidType
	}
	if sizeBytes <= 0 || sizeBytes > MaxOriginalBytes {
		return ErrInvalidSize
	}
	if width <= 0 || height <= 0 || width > MaxOptimizedLongSide || height > MaxOptimizedLongSide {
		return ErrInvalidDimension
	}
	return nil
}

func SupportedExtension(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	default:
		return false
	}
}

func ExtensionForContentType(contentType string) (string, bool) {
	switch contentType {
	case ContentTypeJPEG:
		return ".jpg", true
	case ContentTypePNG:
		return ".png", true
	case ContentTypeWebP:
		return ".webp", true
	default:
		return "", false
	}
}

func DetectContentType(header []byte) (string, bool) {
	if len(header) >= 3 && header[0] == 0xff && header[1] == 0xd8 && header[2] == 0xff {
		return ContentTypeJPEG, true
	}
	if len(header) >= 8 && bytes.Equal(header[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return ContentTypePNG, true
	}
	if len(header) >= 12 && string(header[:4]) == "RIFF" && string(header[8:12]) == "WEBP" {
		return ContentTypeWebP, true
	}
	return "", false
}

func Inspect(r io.Reader, maxBytes int64) (*ImageInfo, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrInvalidSize
	}

	contentType, ok := DetectContentType(data)
	if !ok {
		return nil, ErrInvalidType
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalidImage
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil, ErrInvalidDimension
	}

	return &ImageInfo{
		ContentType: contentType,
		Width:       config.Width,
		Height:      config.Height,
		SizeBytes:   int64(len(data)),
	}, nil
}

func ResizeToFit(width int, height int, maxSide int) (int, int) {
	if width <= 0 || height <= 0 || maxSide <= 0 {
		return 0, 0
	}
	if width <= maxSide && height <= maxSide {
		return width, height
	}

	if width >= height {
		nextHeight := height * maxSide / width
		if nextHeight < 1 {
			nextHeight = 1
		}
		return maxSide, nextHeight
	}

	nextWidth := width * maxSide / height
	if nextWidth < 1 {
		nextWidth = 1
	}
	return nextWidth, maxSide
}
