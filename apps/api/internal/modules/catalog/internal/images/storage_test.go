//go:build integration

package images_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage/storagetest"
)

func TestImageIsReadBackFromStorage(t *testing.T) {
	store, err := storage.New(storagetest.New(t))
	if err != nil {
		t.Fatal(err)
	}

	uploader := images.New(store)

	tests := map[string]struct {
		file        []byte
		contentType string
	}{
		"JPEG":                      {file: smallJPEG(20, 10), contentType: "image/jpeg"},
		"PNG with 10,000,000 bytes": {file: largestPNG(), contentType: "image/png"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()

			image, err := uploader.Upload(ctx, bytes.NewReader(test.file))
			if err != nil {
				t.Fatal(err)
			}

			stored, err := store.Read(ctx, image.Key)
			if err != nil {
				t.Fatal(err)
			}

			if stored.ContentType != test.contentType {
				t.Errorf("stored as %q, want %q", stored.ContentType, test.contentType)
			}

			if !bytes.Equal(stored.Content, test.file) {
				t.Error("the stored bytes are not those that were sent")
			}
		})
	}
}
