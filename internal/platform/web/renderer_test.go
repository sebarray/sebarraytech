package web

import "testing"

func TestNewRendererParsesTemplates(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
	if renderer == nil {
		t.Fatal("NewRenderer() returned nil renderer")
	}
}
