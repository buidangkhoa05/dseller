package storage_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

// newAcceptingStore has a server that accepts everything.
func newAcceptingStore(t *testing.T) (*storage.Store, *server) {
	t.Helper()

	accepting := newServer(t, asS3(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
		}
	}))

	return openStore(t, settingsFor(accepting.url)), accepting
}

func TestKeys(t *testing.T) {
	tests := map[string]struct {
		key     string
		isValid bool
	}{
		"parts":              {key: "catalog/images/a-b_c9", isValid: true},
		"one letter":         {key: "a", isValid: true},
		"longest":            {key: strings.Repeat("a", 200), isValid: true},
		"too long":           {key: strings.Repeat("a", 201)},
		"empty":              {key: ""},
		"parent folder":      {key: "a/../b"},
		"dot":                {key: "a.png"},
		"empty part":         {key: "a//b"},
		"slash at the start": {key: "/a"},
		"slash at the end":   {key: "a/"},
		"only a slash":       {key: "/"},
		"space":              {key: "a b"},
		"capitals":           {key: "aB"},
		"Vietnamese letters": {key: "ảnh"},
		"line break":         {key: "a\n"},
	}

	store, server := newAcceptingStore(t)

	for name, test := range tests {
		for action, operation := range operations(t, store, randomFile(1)) {
			t.Run(name+" "+action, func(t *testing.T) {
				before := server.requests.Load()
				err := operation(context.Background(), test.key)
				requests := server.requests.Load() - before

				if test.isValid {
					if err != nil || requests != 1 {
						t.Fatalf("got %v after %d requests", err, requests)
					}

					return
				}

				requireFailure(t, err)
				requireNoRequest(t, requests)
			})
		}
	}
}

func requireNoRequest(t *testing.T, requests int64) {
	t.Helper()

	if requests != 0 {
		t.Fatalf("the server got %d requests", requests)
	}
}

func TestSaveRefusesWithoutARequest(t *testing.T) {
	tests := map[string]storage.File{
		"one byte too many":          randomFile(storage.MaxFileSize + 1),
		"no type":                    {ContentType: ""},
		"only spaces":                {ContentType: "   "},
		"space before the type":      {ContentType: " image/png"},
		"space after the type":       {ContentType: "image/png "},
		"tab before the type":        {ContentType: "\timage/png"},
		"tab in the type":            {ContentType: "image/png;\ta=b"},
		"line break in the type":     {ContentType: "image/png\r\nX-Other: 1"},
		"line break after the type":  {ContentType: "image/png\n"},
		"Vietnamese letters in type": {ContentType: "ảnh/png"},
	}

	store, server := newAcceptingStore(t)

	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			before := server.requests.Load()
			err := store.Save(context.Background(), key, file)

			requireFailure(t, err)
			requireNoRequest(t, server.requests.Load()-before)
		})
	}
}
