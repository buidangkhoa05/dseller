package images_test

import (
	"errors"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

func requireRefusal(t *testing.T, err error, want images.Refusal) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

// requireNoRefusal checks for an error that says nothing about the image, and has the cause.
func requireNoRefusal(t *testing.T, err, cause error) {
	t.Helper()

	if refusal, isRefusal := errors.AsType[images.Refusal](err); isRefusal {
		t.Fatalf("the image was refused: %v", refusal)
	}

	if !errors.Is(err, cause) {
		t.Fatalf("got %v, want %v", err, cause)
	}
}
