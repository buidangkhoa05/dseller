package images_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

// slowDecoder needs a while for each image, and counts how many it decodes at once.
type slowDecoder struct {
	takes   time.Duration
	panics  atomic.Bool
	running atomic.Int64
	most    atomic.Int64
}

func (d *slowDecoder) decode(_ io.Reader, decode func() error) error {
	if d.panics.Load() {
		panic("the decoder is broken")
	}

	running := d.running.Add(1)
	defer d.running.Add(-1)

	for most := d.most.Load(); running > most && !d.most.CompareAndSwap(most, running); {
		most = d.most.Load()
	}

	time.Sleep(d.takes)

	return decode()
}

// uploadMany starts uploads of a valid image, which must all succeed.
func uploadMany(t *testing.T, uploader *images.Uploader, count int) *sync.WaitGroup {
	t.Helper()

	var uploads sync.WaitGroup
	for range count {
		uploads.Go(func() {
			if _, err := uploader.Upload(t.Context(), bytes.NewReader(blackPNG(20, 10))); err != nil {
				t.Error(err)
			}
		})
	}

	return &uploads
}

// requireTwoTurns checks inside a synctest bubble that no turn is taken or lost.
func requireTwoTurns(t *testing.T, uploader *images.Uploader, decoder *slowDecoder) {
	t.Helper()

	uploads := uploadMany(t, uploader, 3)
	synctest.Wait()

	if running := decoder.running.Load(); running != 2 {
		t.Errorf("%d of 3 images are decoded at once, want 2", running)
	}

	uploads.Wait()
}

func TestTwoImagesAreDecodedAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		decoder := &slowDecoder{takes: decodeLimit - 1}
		started := time.Now()

		// The last ones wait far longer than the limit for decoding, which does not count.
		uploadMany(t, images.NewWithDecoder(&fakeStorage{}, decoder.decode), 10).Wait()

		if most := decoder.most.Load(); most != 2 {
			t.Errorf("%d images were decoded at once, want 2", most)
		}

		if took := time.Since(started); took != 5*decoder.takes {
			t.Errorf("10 images took %v, want %v", took, 5*decoder.takes)
		}
	})
}

func TestCallerStopsWaiting(t *testing.T) {
	for name, ending := range endingsAfter(time.Second) {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				decoder := &slowDecoder{takes: 10 * time.Second}
				uploader := images.NewWithDecoder(&fakeStorage{}, decoder.decode)

				others := uploadMany(t, uploader, 2)
				synctest.Wait()

				ctx, cancel := ending.start(t.Context())
				defer cancel()

				started := time.Now()

				_, err := uploader.Upload(ctx, bytes.NewReader(blackPNG(20, 10)))

				requireNoRefusal(t, err, ending.want)
				if took := time.Since(started); took != time.Second {
					t.Errorf("the wait ended after %v, want 1s", took)
				}

				others.Wait()
				requireTwoTurns(t, uploader, decoder)
			})
		})
	}
}

// Many times, because a select would pick at random between the context and a free turn.
func TestContextHadEndedBefore(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	uploader := images.NewWithDecoder(unusedStorage(t), func(io.Reader, func() error) error {
		t.Error("the image was decoded")
		return nil
	})

	for range 50 {
		_, err := uploader.Upload(ctx, bytes.NewReader(blackPNG(20, 10)))

		requireNoRefusal(t, err, context.Canceled)
	}
}

func TestRefusalNeedsNoTurn(t *testing.T) {
	files := map[string]struct {
		content []byte
		want    images.Refusal
	}{
		"empty":           {content: nil, want: images.Damaged},
		"wrong type":      {content: []byte("GIF89a"), want: images.TypeNotSupported},
		"too many pixels": {content: pngFile(greyHeader(40_000_001, 1).chunk()), want: images.TooManyPixels},
	}

	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				uploader := images.NewWithDecoder(&fakeStorage{}, (&slowDecoder{takes: time.Second}).decode)
				others := uploadMany(t, uploader, 2)
				synctest.Wait()

				ended, cancel := context.WithCancel(t.Context())
				cancel()

				started := time.Now()
				for _, ctx := range []context.Context{t.Context(), ended} {
					_, err := uploader.Upload(ctx, bytes.NewReader(file.content))

					requireRefusal(t, err, file.want)
				}

				if took := time.Since(started); took != 0 {
					t.Errorf("the refusals took %v", took)
				}

				others.Wait()
			})
		})
	}
}

func TestTurnIsFreeAfterAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		decoder := &slowDecoder{takes: time.Second}
		uploader := images.NewWithDecoder(&fakeStorage{}, decoder.decode)

		cut := blackPNG(20, 10)[:60]
		for range 3 {
			_, err := uploader.Upload(t.Context(), bytes.NewReader(cut))

			requireRefusal(t, err, images.Damaged)
		}

		decoder.panics.Store(true)
		for range 3 {
			requirePanic(t, func() {
				_, _ = uploader.Upload(t.Context(), bytes.NewReader(blackPNG(20, 10)))
			})
		}

		decoder.panics.Store(false)
		requireTwoTurns(t, uploader, decoder)
	})
}

func requirePanic(t *testing.T, call func()) {
	t.Helper()

	defer func() {
		if recover() == nil {
			t.Error("the panic did not reach the caller")
		}
	}()

	call()
}

func TestSlowSenderHoldsNoTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		decoder := &slowDecoder{takes: time.Second}
		uploader := images.NewWithDecoder(&fakeStorage{}, decoder.decode)

		content, sending := io.Pipe()
		defer func() { _ = content.Close() }()

		var slow sync.WaitGroup
		for range 2 {
			slow.Go(func() {
				_, err := uploader.Upload(t.Context(), content)

				if !errors.Is(err, errConnection) {
					t.Errorf("got %v, want %v", err, errConnection)
				}
			})
		}

		requireTwoTurns(t, uploader, decoder)

		_ = sending.CloseWithError(errConnection)
		slow.Wait()
	})
}

func TestBrokenSenderHoldsNoTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		decoder := &slowDecoder{takes: time.Second}
		uploader := images.NewWithDecoder(&fakeStorage{}, decoder.decode)

		for range 3 {
			requirePanic(t, func() { _, _ = uploader.Upload(t.Context(), panickingReader{}) })
		}

		requireTwoTurns(t, uploader, decoder)
	})
}

type panickingReader struct{}

func (panickingReader) Read([]byte) (int, error) { panic("the sender is broken") }

func TestUnusualReaders(t *testing.T) {
	file := blackPNG(20, 10)

	readers := map[string]io.Reader{
		"one byte at a time":      iotest.OneByteReader(bytes.NewReader(file)),
		"the end with last bytes": iotest.DataErrReader(bytes.NewReader(file)),
		"empty reads":             &pausingReader{content: bytes.NewReader(file)},
	}

	for name, reader := range readers {
		t.Run(name, func(t *testing.T) {
			if _, err := images.New(&fakeStorage{}).Upload(t.Context(), reader); err != nil {
				t.Error(err)
			}
		})
	}
}

// pausingReader gives nothing every second time, without an error.
type pausingReader struct {
	content io.Reader
	pauses  bool
}

func (r *pausingReader) Read(buffer []byte) (int, error) {
	r.pauses = !r.pauses
	if r.pauses {
		return 0, nil
	}

	return r.content.Read(buffer)
}

func TestUploadersShareNoTurns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		decoder := &slowDecoder{takes: time.Second}

		first := uploadMany(t, images.NewWithDecoder(&fakeStorage{}, decoder.decode), 3)
		second := uploadMany(t, images.NewWithDecoder(&fakeStorage{}, decoder.decode), 3)
		synctest.Wait()

		if running := decoder.running.Load(); running != 4 {
			t.Errorf("%d images are decoded at once, want 4", running)
		}

		first.Wait()
		second.Wait()
	})
}

// A turn becomes free while a waiting request is cancelled. This needs real time, in which both
// can happen at the same moment.
func TestTurnIsNotLostWhenTheWaitEnds(t *testing.T) {
	const (
		rounds   = 300
		patience = 10 * time.Second // far more than a round needs
	)

	gate := &gatedDecoder{entered: make(chan struct{}, 3)}
	uploader := images.NewWithDecoder(&fakeStorage{}, gate.decode)
	file := blackPNG(20, 10)
	gotTurn := 0

	for round := range rounds {
		gate.open = make(chan struct{})
		others := uploadMany(t, uploader, 2)

		for range 2 {
			select {
			case <-gate.entered:
			case <-time.After(patience):
				t.Fatalf("a turn is lost after %d rounds", round)
			}
		}

		waiting, cancel := context.WithCancel(t.Context())
		time.AfterFunc(rand.N(5*time.Millisecond), cancel)
		close(gate.open)

		_, err := uploader.Upload(waiting, bytes.NewReader(file))
		if err == nil {
			gotTurn++
		} else if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want %v or no error", err, context.Canceled)
		}

		others.Wait()
		cancel()
		gate.empty()
	}

	t.Logf("the waiting image got its turn %d times and was cancelled %d times", gotTurn, rounds-gotTurn)
}

// gatedDecoder says when an image is in the decoder, and keeps it there until it is opened.
type gatedDecoder struct {
	entered chan struct{}
	open    chan struct{}
}

func (d *gatedDecoder) decode(_ io.Reader, decode func() error) error {
	d.entered <- struct{}{}
	<-d.open

	return decode()
}

// empty forgets the image that may have come after the first two.
func (d *gatedDecoder) empty() {
	select {
	case <-d.entered:
	default:
	}
}
