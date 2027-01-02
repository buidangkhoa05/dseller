package images_test

import (
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

// The web app will translate these codes, so they must not change.
func TestRefusalCodes(t *testing.T) {
	codes := map[images.Refusal]string{
		images.TooLarge:         "image_too_large",
		images.TooManyPixels:    "image_too_many_pixels",
		images.TypeNotSupported: "image_type_not_supported",
		images.Damaged:          "image_damaged",
	}

	if len(codes) != 4 {
		t.Errorf("got %d different codes, want 4", len(codes))
	}

	for refusal, want := range codes {
		if refusal.Error() != want {
			t.Errorf("got %q, want %q", refusal.Error(), want)
		}
	}
}
