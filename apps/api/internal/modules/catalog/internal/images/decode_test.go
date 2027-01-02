package images_test

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

func TestCutFile(t *testing.T) {
	files := map[string][]byte{
		"PNG":              blackPNG(20, 10),
		"JPEG":             smallJPEG(20, 10),
		"progressive JPEG": progressive{width: 20, height: 10, components: 3, extraScans: 2}.build(),
	}

	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			for length := range file {
				_, err := upload(t, file[:length])
				if _, isRefusal := errors.AsType[images.Refusal](err); !isRefusal {
					t.Errorf("cut after %d of %d bytes: got %v, want a refusal", length, len(file), err)
				}

				// A broken upload gives this error, and it is no refusal.
				if errors.Is(err, io.ErrUnexpectedEOF) {
					t.Errorf("cut after %d bytes: looks like a broken upload: %v", length, err)
				}
			}
		})
	}
}

// A PNG has checksums. A JPEG has none, so a changed byte in it can stay unnoticed.
func TestChangedByteInPNG(t *testing.T) {
	file := blackPNG(20, 10)

	for position := range file {
		changed := bytes.Clone(file)
		changed[position] ^= 1

		_, err := upload(t, changed)
		if _, isRefusal := errors.AsType[images.Refusal](err); !isRefusal {
			t.Errorf("byte %d changed: got %v, want a refusal", position, err)
		}
	}
}

func TestPixelsDoNotFitTheHeader(t *testing.T) {
	tests := map[string][]byte{
		"fewer": pngFile(greyHeader(20, 10).chunk(), blackPixels(20, 9), pngChunk("IEND", nil)),
		"more":  pngFile(greyHeader(20, 10).chunk(), blackPixels(20, 11), pngChunk("IEND", nil)),
		"none":  pngFile(greyHeader(20, 10).chunk(), pngChunk("IEND", nil)),
	}

	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := upload(t, file)

			requireRefusal(t, err, images.Damaged)
		})
	}
}

func TestDataThatUnpacksToHundredsOfMegabytes(t *testing.T) {
	file := pngFile(greyHeader(100, 100).chunk(), pngChunk("IDAT", compressedBomb(300)), pngChunk("IEND", nil))
	read := 0

	uploader := images.NewWithDecoder(unusedStorage(t), func(content io.Reader, decode func() error) error {
		err := decode()
		unread, _ := io.Copy(io.Discard, content)
		read = len(file) - int(unread)

		return err
	})

	_, err := uploader.Upload(t.Context(), bytes.NewReader(file))

	requireRefusal(t, err, images.Damaged)
	if !strings.Contains(err.Error(), "too much pixel data") {
		t.Errorf("refused for another reason: %v", err)
	}

	if read > 10_000 {
		t.Errorf("%d of %d bytes were read before the refusal", read, len(file))
	}
}

// compressedBomb unpacks to this many MiB of zeros. Compressing them all would take seconds, so
// it repeats one block. Only the checksum at the end is missing.
func compressedBomb(megabytes int) []byte {
	var packed bytes.Buffer
	writer := zlib.NewWriter(&packed)
	zeros := make([]byte, 1<<20)

	_, _ = writer.Write(zeros)
	_ = writer.Flush()
	first := bytes.Clone(packed.Bytes())

	_, _ = writer.Write(zeros)
	_ = writer.Flush()
	next := packed.Bytes()[len(first):]

	return slices.Concat(first, bytes.Repeat(next, megabytes-1))
}

func TestColoursWithFourComponents(t *testing.T) {
	cmyk := progressive{width: 20, height: 10, components: 4}

	_, err := upload(t, cmyk.build())
	requireRefusal(t, err, images.TypeNotSupported)

	cmyk.hasAdobe = true
	if _, err := upload(t, cmyk.build()); err != nil {
		t.Errorf("with the Adobe part: %v", err)
	}
}

func TestLargestImages(t *testing.T) {
	tests := map[string][]byte{
		"40,000,000 pixels": blackPNG(8000, 5000),
		"10,000,000 bytes":  largestPNG(),
	}

	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := upload(t, file)
			if err != nil {
				t.Fatal(err)
			}

			if got.Size != len(file) {
				t.Errorf("got %d bytes, want %d", got.Size, len(file))
			}
		})
	}
}

// largestPNG has exactly maxBytes.
func largestPNG() []byte {
	// An unknown chunk fills the file. It has 12 bytes around its content.
	padding := maxBytes - len(blackPNG(20, 10)) - 12

	return blackPNG(20, 10, pngChunk("teSt", make([]byte, padding)))
}

// Known limits, until the images are encoded again (E11).
func TestAcceptedWithHiddenContent(t *testing.T) {
	animation := slices.Concat(
		pngChunk("acTL", []byte{0, 0, 0, 2, 0, 0, 0, 0}),
		pngChunk("fdAT", []byte("another picture")),
	)

	tests := map[string][]byte{
		"JPEG with a ZIP behind it": append(smallJPEG(20, 10), "PK\x03\x04 a ZIP file"...),
		"PNG with HTML behind it":   append(blackPNG(20, 10), "<script>alert(1)</script>"...),
		"animated PNG":              blackPNG(20, 10, animation),
	}

	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := upload(t, file); err != nil {
				t.Error(err)
			}
		})
	}
}
