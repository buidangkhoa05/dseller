package images_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

const maxBytes = 10_000_000

var errConnection = errors.New("connection lost")

// sender gives size bytes, the last ones together with err, and counts them. It fails the test
// when it is asked for more, as a sender that hangs would.
type sender struct {
	t    *testing.T
	left int
	err  error
	sent int
}

func (s *sender) Read(data []byte) (int, error) {
	if s.left == 0 {
		s.t.Error("read again after the last byte")
		return 0, io.EOF
	}

	count := min(len(data), s.left)
	s.left -= count
	s.sent += count

	if s.left == 0 {
		return count, s.err
	}

	return count, nil
}

func TestTooManyBytes(t *testing.T) {
	tests := map[string]struct {
		size int
		err  error
	}{
		"much more":                         {size: 3 * maxBytes},
		"one more, then silence":            {size: maxBytes + 1},
		"one more, with the end":            {size: maxBytes + 1, err: io.EOF},
		"one more, and the connection ends": {size: maxBytes + 1, err: errConnection},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			from := &sender{t: t, left: test.size, err: test.err}

			_, err := images.New(unusedStorage(t)).Upload(t.Context(), from)

			requireRefusal(t, err, images.TooLarge)
			if from.sent != maxBytes+1 {
				t.Errorf("%d bytes were read, want %d", from.sent, maxBytes+1)
			}
		})
	}
}

func TestReadingFails(t *testing.T) {
	start := []byte("\xff\xd8\xff")

	tests := map[string]struct {
		content io.Reader
		want    error
	}{
		"at the start":         {content: iotest.ErrReader(errConnection), want: errConnection},
		"in the middle":        {content: io.MultiReader(bytes.NewReader(start), iotest.ErrReader(errConnection)), want: errConnection},
		"with the last bytes":  {content: &sender{t: t, left: 10, err: errConnection}, want: errConnection},
		"at 10,000,000 bytes":  {content: &sender{t: t, left: maxBytes, err: errConnection}, want: errConnection},
		"a broken HTTP upload": {content: &sender{t: t, left: 10, err: io.ErrUnexpectedEOF}, want: io.ErrUnexpectedEOF},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := images.New(unusedStorage(t)).Upload(t.Context(), test.content)

			requireNoRefusal(t, err, test.want)
		})
	}
}
