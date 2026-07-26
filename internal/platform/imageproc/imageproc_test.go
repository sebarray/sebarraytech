package imageproc

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func TestResizeToFitLargeLandscape(t *testing.T) {
	width, height := ResizeToFit(4000, 3000, MaxOptimizedLongSide)
	if width != 1600 || height != 1200 {
		t.Fatalf("ResizeToFit() = %dx%d, want 1600x1200", width, height)
	}
}

func TestResizeToFitDoesNotUpscale(t *testing.T) {
	width, height := ResizeToFit(800, 600, MaxOptimizedLongSide)
	if width != 800 || height != 600 {
		t.Fatalf("ResizeToFit() = %dx%d, want 800x600", width, height)
	}
}

func TestResizeToFitLargePortrait(t *testing.T) {
	width, height := ResizeToFit(3000, 4000, MaxOptimizedLongSide)
	if width != 1200 || height != 1600 {
		t.Fatalf("ResizeToFit() = %dx%d, want 1200x1600", width, height)
	}
}

func TestValidateCandidate(t *testing.T) {
	tests := []struct {
		name      string
		filename  string
		sizeBytes int64
		wantErr   error
	}{
		{name: "jpeg", filename: "photo.jpg", sizeBytes: 1024},
		{name: "png", filename: "photo.png", sizeBytes: 1024},
		{name: "webp", filename: "photo.webp", sizeBytes: 1024},
		{name: "invalid extension", filename: "photo.txt", sizeBytes: 1024, wantErr: ErrInvalidExtension},
		{name: "too large", filename: "photo.jpg", sizeBytes: MaxOriginalBytes + 1, wantErr: ErrInvalidSize},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCandidate(tt.filename, tt.sizeBytes)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateCandidate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestInspectRejectsNonImage(t *testing.T) {
	_, err := Inspect(bytes.NewBufferString("not an image"), MaxOriginalBytes)
	if !errors.Is(err, ErrInvalidType) {
		t.Fatalf("Inspect() error = %v, want ErrInvalidType", err)
	}
}

func TestInspectJPEG(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			img.Set(x, y, color.RGBA{R: 120, G: 40, B: 20, A: 255})
		}
	}
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatalf("jpeg.Encode() error = %v", err)
	}

	info, err := Inspect(&buf, MaxOriginalBytes)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if info.ContentType != ContentTypeJPEG || info.Width != 32 || info.Height != 24 {
		t.Fatalf("info = %+v", info)
	}
}
