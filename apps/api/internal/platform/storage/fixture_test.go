package storage_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

const (
	key      = "catalog/images/file"
	otherKey = "catalog/images/other"
)

func openStore(t *testing.T, settings storage.Settings) *storage.Store {
	t.Helper()

	store, err := storage.New(settings)
	if err != nil {
		t.Fatal(err)
	}

	return store
}

// randomFile has other content each time.
func randomFile(size int) storage.File {
	content := make([]byte, size)
	_, _ = rand.Read(content)

	return storage.File{ContentType: "image/png", Content: content}
}

func isSame(a, b storage.File) bool {
	return a.ContentType == b.ContentType && bytes.Equal(a.Content, b.Content)
}

// operations are all that a Store can do, for failures that concern each of them.
func operations(t *testing.T, store *storage.Store, file storage.File) map[string]func(context.Context, string) error {
	t.Helper()

	return map[string]func(context.Context, string) error{
		"save": func(ctx context.Context, key string) error { return store.Save(ctx, key, file) },
		"read": func(ctx context.Context, key string) error {
			got, err := store.Read(ctx, key)
			if err != nil && !isSame(got, storage.File{}) {
				t.Errorf("%d bytes came with the error", len(got.Content))
			}

			return err
		},
		"delete": store.Delete,
	}
}

// requireFailure checks for an error that does not claim that only the file is missing.
func requireFailure(t *testing.T, err error) {
	t.Helper()

	if err == nil || errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("got %v, want another error", err)
	}
}

func settingsFor(endpoint string) storage.Settings {
	return storage.Settings{
		Endpoint:  endpoint,
		Region:    "us-east-1",
		Bucket:    "images",
		AccessKey: "key",
		SecretKey: storage.NewSecret(rand.Text()),
	}
}
