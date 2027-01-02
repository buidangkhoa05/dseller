package images_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/modules/catalog/internal/images"
)

func TestAcceptedImage(t *testing.T) {
	tests := map[string]struct {
		file []byte
		want images.Image
	}{
		"PNG":  {file: blackPNG(20, 10), want: images.Image{ContentType: "image/png", Width: 20, Height: 10}},
		"JPEG": {file: smallJPEG(20, 10), want: images.Image{ContentType: "image/jpeg", Width: 20, Height: 10}},
		"JPEG with a rotation and a preview": {
			file: afterStart(smallJPEG(20, 10), exifWithPreview(smallJPEG(8, 4))),
			want: images.Image{ContentType: "image/jpeg", Width: 20, Height: 10},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			test.want.Size = len(test.file)

			got, err := upload(t, test.file)
			if err != nil {
				t.Fatal(err)
			}

			got.Key = "" // random, see TestImageIsSaved
			if got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

// exifWithPreview says that the image must be turned by 90 degrees to be shown.
func exifWithPreview(preview []byte) []byte {
	const (
		header    = "Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08"
		rotated   = "\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00"
		noMoreIFD = "\x00\x00\x00\x00"
	)

	return segment(markerEXIF, append([]byte(header+rotated+noMoreIFD), preview...))
}

func TestTypeComesFromTheContent(t *testing.T) {
	tests := map[string]string{
		"text":                     "a photo, really",
		"HTML":                     "<!DOCTYPE html><script>alert(1)</script>",
		"SVG":                      `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"GIF":                      "GIF89a\x01\x00\x01\x00\x00\x00\x00;",
		"WebP":                     "RIFF\x1a\x00\x00\x00WEBPVP8L",
		"two bytes of a JPEG":      jpegStart,
		"a part of a PNG start":    pngSignature[:7],
		"a space before a PNG":     " " + string(blackPNG(2, 2)),
		"text before a JPEG":       "photo" + string(smallJPEG(2, 2)),
		"10,000,000 bytes of text": strings.Repeat("a", maxBytes),
	}

	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := upload(t, []byte(content))

			requireRefusal(t, err, images.TypeNotSupported)
		})
	}
}

func TestEmptyFile(t *testing.T) {
	_, err := upload(t, nil)

	requireRefusal(t, err, images.Damaged)
}

func TestPNGHeader(t *testing.T) {
	const maxSide = 1<<31 - 1

	tests := map[string]struct {
		header      pngHeader
		badChecksum bool
		want        images.Refusal
	}{
		"one pixel too many":   {header: greyHeader(40_000_001, 1), want: images.TooManyPixels},
		"just below 2^60":      {header: greyHeader(1<<30, 1<<30-1), want: images.TooManyPixels},
		"exactly 2^60":         {header: greyHeader(1<<30, 1<<30), want: images.TypeNotSupported},
		"the largest sides":    {header: greyHeader(maxSide, maxSide), want: images.TypeNotSupported},
		"no width":             {header: greyHeader(0, 10), want: images.Damaged},
		"no height":            {header: greyHeader(10, 0), want: images.Damaged},
		"width 2^31":           {header: greyHeader(1<<31, 1), want: images.Damaged},
		"height 2^31":          {header: greyHeader(1, 1<<31), want: images.Damaged},
		"unknown depth":        {header: pngHeader{width: 10, height: 10, depth: 3}, want: images.TypeNotSupported},
		"unknown depth, large": {header: pngHeader{width: 100_000, height: 100_000, depth: 3}, want: images.TypeNotSupported},
		"unknown compression": {
			header: pngHeader{width: 10, height: 10, depth: 8, compression: 1}, want: images.TypeNotSupported,
		},
		"unknown filter": {
			header: pngHeader{width: 10, height: 10, depth: 8, filter: 1}, want: images.TypeNotSupported,
		},
		"unknown interlace": {
			header: pngHeader{width: 10, height: 10, depth: 8, interlace: 2}, want: images.Damaged,
		},
		"wrong checksum":        {header: greyHeader(10, 10), badChecksum: true, want: images.Damaged},
		"wrong checksum, large": {header: greyHeader(100_000, 100_000), badChecksum: true, want: images.Damaged},
		"wrong checksum, 2^60": {
			header: greyHeader(1<<30, 1<<30), badChecksum: true, want: images.TypeNotSupported,
		},
		"wrong checksum, unknown depth": {
			header: pngHeader{width: 10, height: 10, depth: 3}, badChecksum: true, want: images.TypeNotSupported,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			file := pngFile(test.header.chunk())
			if test.badChecksum {
				file[len(file)-1] ^= 1
			}

			_, err := upload(t, file)

			requireRefusal(t, err, test.want)
		})
	}
}

func TestJPEGHeader(t *testing.T) {
	const large = 65535

	hugeFrame := frame(markerBaseline, 8, large, large, 1)

	tests := map[string]struct {
		parts [][]byte
		want  images.Refusal
	}{
		"too many pixels, JFIF":           {parts: [][]byte{jfif(), hugeFrame}, want: images.TooManyPixels},
		"too many pixels, start of scan":  {parts: [][]byte{hugeFrame, scanStart()}, want: images.TooManyPixels},
		"too many pixels, ends with size": {parts: [][]byte{hugeFrame}, want: images.Damaged},
		"no width":                        {parts: [][]byte{frame(markerBaseline, 8, 0, 10, 1), scanStart()}, want: images.Damaged},
		"no height":                       {parts: [][]byte{frame(markerBaseline, 8, 10, 0, 1), scanStart()}, want: images.Damaged},
		"12-bit":                          {parts: [][]byte{frame(markerExtended, 12, 10, 10, 1)}, want: images.TypeNotSupported},
		"12-bit, large":                   {parts: [][]byte{frame(markerExtended, 12, large, large, 1)}, want: images.TypeNotSupported},
		"lossless, large":                 {parts: [][]byte{frame(markerLossless, 8, large, large, 1)}, want: images.TypeNotSupported},
		"arithmetic":                      {parts: [][]byte{frame(markerArithmetic, 8, 10, 10, 1)}, want: images.TypeNotSupported},
		"only the start":                  {parts: [][]byte{{0xff}}, want: images.Damaged},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := upload(t, append([]byte(jpegStart), slices.Concat(test.parts...)...))

			requireRefusal(t, err, test.want)
		})
	}
}

// Apart from its size, this file is complete.
func TestJPEGWithoutHeight(t *testing.T) {
	_, err := upload(t, progressive{width: 20, height: 0, components: 1}.build())

	requireRefusal(t, err, images.Damaged)
}

// An error can end up in a log, so text of a stranger does not belong in it.
func TestRefusalHasNoTextFromTheFile(t *testing.T) {
	const text = "SECRET"

	files := map[string][]byte{
		"text": []byte(text),
		"PNG":  append([]byte(pngSignature), strings.Repeat(text, 10)...),
		"JPEG": append([]byte("\xff\xd8\xff"), strings.Repeat(text, 10)...),
	}

	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			_, err := upload(t, file)
			if err == nil {
				t.Fatal("the image was accepted")
			}

			if strings.Contains(err.Error(), text) {
				t.Errorf("the error has text from the file: %v", err)
			}
		})
	}
}

// upload checks that only an accepted image is saved.
func upload(t *testing.T, file []byte) (images.Image, error) {
	t.Helper()

	files := &fakeStorage{}

	got, err := images.New(files).Upload(t.Context(), bytes.NewReader(file))
	if err == nil {
		return got, nil
	}

	if got != (images.Image{}) {
		t.Errorf("%+v came with the error", got)
	}

	if len(files.saved) != 0 {
		t.Error("the image was saved")
	}

	return got, err
}
