package images_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

// fakeStorage remembers what is saved. Without a save function, every save succeeds.
type fakeStorage struct {
	save func(context.Context) error

	mutex sync.Mutex
	saved []savedFile
}

type savedFile struct {
	key  string
	file storage.File
}

func (s *fakeStorage) Save(ctx context.Context, key string, file storage.File) error {
	s.mutex.Lock()
	s.saved = append(s.saved, savedFile{key: key, file: file})
	s.mutex.Unlock()

	if s.save == nil {
		return nil
	}

	return s.save(ctx)
}

// unusedStorage fails the test when anything is saved.
func unusedStorage(t *testing.T) *fakeStorage {
	t.Helper()

	return &fakeStorage{save: func(context.Context) error {
		t.Error("the image was saved")
		return nil
	}}
}

func requireRefusal(t *testing.T, err error, want images.Refusal) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

// requireNoRefusal checks for an error that says nothing about the image or about storage, and
// has the cause.
func requireNoRefusal(t *testing.T, err, cause error) {
	t.Helper()

	if refusal, isRefusal := errors.AsType[images.Refusal](err); isRefusal {
		t.Fatalf("the image was refused: %v", refusal)
	}

	if errors.Is(err, images.ErrStorage) {
		t.Fatalf("storage is blamed: %v", err)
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
