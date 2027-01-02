package images_test

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"testing"
)

// Other tests need images that are refused for one reason only.
func TestBuiltImagesAreValid(t *testing.T) {
	pngFiles := map[string][]byte{
		"PNG": blackPNG(20, 10),
	}

	for name, file := range pngFiles {
		if _, err := png.Decode(bytes.NewReader(file)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	jpegFiles := map[string][]byte{
		"JPEG":             smallJPEG(20, 10),
		"progressive JPEG": progressive{width: 20, height: 10, components: 3, extraScans: 2}.build(),
		"CMYK JPEG":        progressive{width: 20, height: 10, components: 4, hasAdobe: true}.build(),
	}

	for name, file := range jpegFiles {
		if _, err := jpeg.Decode(bytes.NewReader(file)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
