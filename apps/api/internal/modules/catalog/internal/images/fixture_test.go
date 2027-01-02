package images_test

import (
	"context"
	"errors"
	"testing"
	"time"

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

// ending is a way in which the caller ends its own request.
type ending struct {
	start func(context.Context) (context.Context, context.CancelFunc)
	want  error
}

func endingsAfter(patience time.Duration) map[string]ending {
	return map[string]ending{
		"cancelled": {
			start: func(parent context.Context) (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(parent)
				time.AfterFunc(patience, cancel)

				return ctx, cancel
			},
			want: context.Canceled,
		},
		"own deadline": {
			start: func(parent context.Context) (context.Context, context.CancelFunc) {
				return context.WithTimeout(parent, patience)
			},
			want: context.DeadlineExceeded,
		},
	}
}
