package images

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"runtime"
	"time"
)

// decodeLimit ends the decoding of a hostile image: a JPEG of 200 KB can keep the decoder busy
// for almost a minute. A valid image needs so long only on a server with far too much work.
const decodeLimit = 15 * time.Second

// maxRead is small because a decoder can be stopped only when it reads on. Each byte of a hostile
// JPEG can cost it a visit to thousands of blocks, so after the 4096 bytes that the decoder asks
// for, it can work for 5 seconds. This costs ordinary images nothing that could be measured.
const maxRead = 512

// decodePixels decodes the whole image and throws the pixels away. The header alone does not show
// that a file was cut off or is broken.
func decodePixels(kind format, content io.Reader) error {
	_, err := kind.decode(content)

	return err
}

// checkPixelsInTurn waits for a turn, which it holds only while it decodes.
func (u *Uploader) checkPixelsInTurn(ctx context.Context, kind format, data []byte) error {
	if err := u.turns.take(ctx); err != nil {
		return fmt.Errorf("wait to decode the image: %w", err)
	}

	// Deferred, so that a panic in the decoder does not keep the turn.
	defer func() {
		// This frees the pixels before the next image gets the turn. Two of the worst images at a
		// time then need 1.9 GB instead of 3.2 GB. No test notices when it is missing. It does not
		// limit the memory of the whole process: memoryLimit in cmd/server does.
		runtime.GC()
		u.turns.giveBack()
	}()

	return u.checkPixels(ctx, kind, data)
}

// checkPixels refuses an image that cannot be decoded completely. It stops when the context ends,
// or after decodeLimit, with an error that is no Refusal.
func (u *Uploader) checkPixels(ctx context.Context, kind format, data []byte) error {
	limited, cancel := context.WithTimeout(ctx, decodeLimit)
	defer cancel()

	decodeErr := u.decode(kind, &stoppableReader{ctx: limited, content: bytes.NewReader(data)})

	// The contexts come first, whatever the decoder says: it can hide why a read failed, and a
	// success that came too late does not count.
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("decode the image: %w", err)
	}

	if err := limited.Err(); err != nil {
		return fmt.Errorf("decode the image: stopped after the limit of %v: %w", decodeLimit, err)
	}

	if decodeErr != nil {
		return refusalFor(decodeErr)
	}

	return nil
}

// stoppableReader fails as soon as its context has ended, also for an empty read. It keeps the
// context because io.Reader has no place for one.
type stoppableReader struct {
	ctx     context.Context
	content io.Reader
}

func (r *stoppableReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.content.Read(buffer[:min(len(buffer), maxRead)])
}
