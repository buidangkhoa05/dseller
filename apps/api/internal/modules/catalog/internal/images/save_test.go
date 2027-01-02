package images_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"regexp"
	"sync"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

var (
	validKey = regexp.MustCompile(`^catalog/images/[a-z2-7]{26}$`)

	errUnavailable = errors.New("storage is not available")
)

func TestImageIsSaved(t *testing.T) {
	tests := map[string]struct {
		file        []byte
		contentType string
	}{
		"PNG":  {file: append(blackPNG(20, 10), "and more"...), contentType: "image/png"},
		"JPEG": {file: smallJPEG(20, 10), contentType: "image/jpeg"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			files := &fakeStorage{}

			image, err := images.New(files).Upload(t.Context(), bytes.NewReader(test.file))
			if err != nil {
				t.Fatal(err)
			}

			if len(files.saved) != 1 {
				t.Fatalf("%d files were saved, want 1", len(files.saved))
			}

			saved := files.saved[0]
			if !bytes.Equal(saved.file.Content, test.file) {
				t.Error("the saved bytes are not those that were sent")
			}

			if saved.file.ContentType != test.contentType {
				t.Errorf("saved as %q, want %q", saved.file.ContentType, test.contentType)
			}

			if image.Key != saved.key || !validKey.MatchString(saved.key) {
				t.Errorf("saved under %q, the caller got %q", saved.key, image.Key)
			}
		})
	}
}

func TestSameImageGetsOtherKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const count = 10

		files := &fakeStorage{}
		uploadMany(t, images.New(files), count).Wait()
		uploadMany(t, images.New(files), count).Wait() // another server with the same storage

		keys := map[string]bool{}
		for _, saved := range files.saved {
			keys[saved.key] = true
		}

		if len(keys) != 2*count {
			t.Errorf("%d images have %d keys", 2*count, len(keys))
		}
	})
}

// Each kind of failure must be told apart from the others (AC11, AC12).
func TestKindsOfErrors(t *testing.T) {
	file := blackPNG(20, 10)
	limitOfStorage := func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		<-ctx.Done()

		return ctx.Err()
	}

	tests := map[string]struct {
		content    io.Reader
		save       func(context.Context) error
		decoder    images.Decoder
		isRefusal  bool
		isStorage  bool
		wantInside error
	}{
		"refusal":     {content: bytes.NewReader(nil), isRefusal: true, wantInside: images.Damaged},
		"failed read": {content: iotest.ErrReader(errConnection), wantInside: errConnection},
		"storage failure": {
			content:    bytes.NewReader(file),
			save:       func(context.Context) error { return errUnavailable },
			isStorage:  true,
			wantInside: errUnavailable,
		},
		"time limit of storage": {
			content:    bytes.NewReader(file),
			save:       limitOfStorage,
			isStorage:  true,
			wantInside: context.DeadlineExceeded,
		},
		"time limit of decoding": {
			content:    bytes.NewReader(file),
			decoder:    neverEnds,
			wantInside: context.DeadlineExceeded,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				if test.decoder == nil {
					test.decoder = takes(0)
				}

				uploader := images.NewWithDecoder(&fakeStorage{save: test.save}, test.decoder)

				image, err := uploader.Upload(t.Context(), test.content)

				if _, isRefusal := errors.AsType[images.Refusal](err); isRefusal != test.isRefusal {
					t.Errorf("is a refusal: %v, want %v", isRefusal, test.isRefusal)
				}

				if isStorage := errors.Is(err, images.ErrStorage); isStorage != test.isStorage {
					t.Errorf("is a storage failure: %v, want %v", isStorage, test.isStorage)
				}

				if !errors.Is(err, test.wantInside) {
					t.Errorf("got %v, want %v", err, test.wantInside)
				}

				if image != (images.Image{}) {
					t.Errorf("%+v came with the error", image)
				}
			})
		})
	}
}

// The file may be in storage, so the caller must not take this for a request that ended earlier.
func TestCallerStopsSaving(t *testing.T) {
	for name, ending := range endingsAfter(time.Second) {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := ending.start(t.Context())
				defer cancel()

				files := &fakeStorage{save: func(ctx context.Context) error {
					<-ctx.Done()
					return ctx.Err()
				}}

				image, err := images.New(files).Upload(ctx, bytes.NewReader(blackPNG(20, 10)))

				if !errors.Is(err, images.ErrStorage) || !errors.Is(err, ending.want) {
					t.Errorf("got %v, want both %v and %v", err, images.ErrStorage, ending.want)
				}

				if image != (images.Image{}) {
					t.Errorf("%+v came with the error", image)
				}
			})
		})
	}
}

func TestSlowStorageHoldsNoTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const savingTakes = time.Hour

		files := &fakeStorage{save: func(context.Context) error {
			time.Sleep(savingTakes)
			return nil
		}}

		decoder := &slowDecoder{takes: time.Second}
		uploader := images.NewWithDecoder(files, decoder.decode)
		started := time.Now()

		uploadMany(t, uploader, 6).Wait()

		// Three rounds of decoding, then the last two images are saved.
		if took := time.Since(started); took != 3*time.Second+savingTakes {
			t.Errorf("6 images took %v", took)
		}
	})
}

func TestPanicInStorage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var isBroken sync.Once

		files := &fakeStorage{save: func(context.Context) error {
			isBroken.Do(func() { panic("storage is broken") })
			return nil
		}}

		decoder := &slowDecoder{takes: time.Second}
		uploader := images.NewWithDecoder(files, decoder.decode)

		requirePanic(t, func() {
			_, _ = uploader.Upload(t.Context(), bytes.NewReader(blackPNG(20, 10)))
		})

		requireTwoTurns(t, uploader, decoder)
	})
}
