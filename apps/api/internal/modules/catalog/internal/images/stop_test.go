package images_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

// decodeLimit is written again here, so that a change of the real one does not go unnoticed.
const decodeLimit = 15 * time.Second

// smallImages are decoded at once. Each format hides the reason of a stopped read differently.
func smallImages() map[string][]byte {
	return map[string][]byte{
		"PNG":              blackPNG(20, 10),
		"JPEG":             smallJPEG(20, 10),
		"progressive JPEG": progressive{width: 20, height: 10, components: 3, extraScans: 2}.build(),
	}
}

// takes is a decoder that needs this long before it reads the content.
func takes(duration time.Duration) images.Decoder {
	return func(_ io.Reader, decode func() error) error {
		time.Sleep(duration)

		return decode()
	}
}

// neverEnds is a decoder that works until its content cannot be read any more. It gives up after
// twice the limit, so that a test fails instead of hanging.
func neverEnds(content io.Reader, _ func() error) error {
	for started := time.Now(); time.Since(started) < 2*decodeLimit; {
		// An empty read also works after the last byte has been read.
		if _, err := content.Read(nil); err != nil {
			return err
		}

		time.Sleep(time.Millisecond)
	}

	return errors.New("nothing stopped the decoder")
}

func TestDecodingJustInTime(t *testing.T) {
	for name, file := range smallImages() {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				uploader := images.NewWithDecoder(&fakeStorage{}, takes(decodeLimit-1))

				if _, err := uploader.Upload(t.Context(), bytes.NewReader(file)); err != nil {
					t.Error(err)
				}
			})
		})
	}
}

func TestDecodingTakesTooLong(t *testing.T) {
	decoders := map[string]images.Decoder{
		"stopped at a read": takes(decodeLimit + 1),
		"never ends":        neverEnds,
		"ends without an error, too late": func(_ io.Reader, decode func() error) error {
			err := decode()
			time.Sleep(decodeLimit + 1)

			return err
		},
	}

	for name, decoder := range decoders {
		for format, file := range smallImages() {
			t.Run(name+"/"+format, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					started := time.Now()

					_, err := images.NewWithDecoder(unusedStorage(t), decoder).Upload(t.Context(), bytes.NewReader(file))

					requireNoRefusal(t, err, context.DeadlineExceeded)
					if !strings.Contains(err.Error(), decodeLimit.String()) {
						t.Errorf("the error does not name the limit: %v", err)
					}

					if took := time.Since(started); took > decodeLimit+time.Millisecond {
						t.Errorf("ended after %v", took)
					}
				})
			})
		}
	}
}

func TestCallerStopsDecoding(t *testing.T) {
	const patience = time.Second

	decoders := map[string]images.Decoder{
		"stopped at a read": takes(patience + 1),
		"never ends":        neverEnds,
		"ends without an error, too late": func(_ io.Reader, decode func() error) error {
			err := decode()
			time.Sleep(patience + 1)

			return err
		},
	}

	for name, decoder := range decoders {
		for reason, ending := range endingsAfter(patience) {
			t.Run(name+"/"+reason, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx, cancel := ending.start(t.Context())
					defer cancel()

					started := time.Now()

					_, err := images.NewWithDecoder(unusedStorage(t), decoder).Upload(ctx, bytes.NewReader(blackPNG(20, 10)))

					requireNoRefusal(t, err, ending.want)
					if strings.Contains(err.Error(), decodeLimit.String()) {
						t.Errorf("the error names a limit that was not reached: %v", err)
					}

					if took := time.Since(started); took > patience+time.Millisecond {
						t.Errorf("ended after %v", took)
					}
				})
			})
		}
	}
}

// This one needs real time: a fake clock stands still while a decoder computes.
func TestRealDecoderStopsInTheMiddle(t *testing.T) {
	// Large enough to take far longer than the 5 seconds below, and small enough to end.
	file := progressive{width: 2000, height: 2000, components: 1, extraScans: 5_000}.build()

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	started := time.Now()

	_, err := images.New(unusedStorage(t)).Upload(ctx, bytes.NewReader(file))

	requireNoRefusal(t, err, context.DeadlineExceeded)
	took := time.Since(started)
	t.Logf("%d bytes, stopped after %v", len(file), took)

	if took > 5*time.Second {
		t.Errorf("stopped only after %v", took)
	}
}

// Work between two reads cannot be stopped, so each read must be small (EC30).
func TestDecoderReadsLittleAtATime(t *testing.T) {
	const most = 512

	file := blackPNG(20, 10, pngChunk("teSt", make([]byte, 10_000)))

	uploader := images.NewWithDecoder(&fakeStorage{}, func(content io.Reader, _ func() error) error {
		var read []byte
		for {
			buffer := make([]byte, 4096)
			count, err := content.Read(buffer)
			read = append(read, buffer[:count]...)

			if count > most {
				t.Errorf("one read gave %d bytes, want at most %d", count, most)
			}

			if errors.Is(err, io.EOF) {
				break
			}
		}

		if !bytes.Equal(read, file) {
			t.Error("the decoder did not get the whole file")
		}

		return nil
	})

	if _, err := uploader.Upload(t.Context(), bytes.NewReader(file)); err != nil {
		t.Error(err)
	}
}
