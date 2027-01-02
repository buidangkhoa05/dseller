package images_test

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"testing"
)

// Other tests need images that are refused for one reason only.
func TestBuiltImagesAreValid(t *testing.T) {
	if _, err := png.Decode(bytes.NewReader(blackPNG(20, 10))); err != nil {
		t.Errorf("PNG: %v", err)
	}

	if _, err := jpeg.Decode(bytes.NewReader(smallJPEG(20, 10))); err != nil {
		t.Errorf("JPEG: %v", err)
	}
}
