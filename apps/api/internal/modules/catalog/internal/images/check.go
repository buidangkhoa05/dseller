package images

import (
	"bytes"
	"fmt"
	"image"
)

// findFormat looks only at the content. What the sender claims about it does not count.
func findFormat(data []byte) (format, error) {
	if len(data) == 0 {
		return format{}, fmt.Errorf("%w: the file is empty", Damaged)
	}

	for _, accepted := range acceptedFormats {
		if bytes.HasPrefix(data, []byte(accepted.start)) {
			return accepted, nil
		}
	}

	return format{}, TypeNotSupported
}

// checkHeader returns the size that the file states. It does not read any pixels.
func checkHeader(format format, data []byte) (image.Config, error) {
	header, err := format.decodeHeader(bytes.NewReader(data))
	if err != nil {
		return image.Config{}, refusalFor(err)
	}

	if header.Width < 1 || header.Height < 1 {
		return image.Config{}, fmt.Errorf("%w: it has no width or height", Damaged)
	}

	// Both sides are below 2^31, so this cannot overflow.
	pixels := int64(header.Width) * int64(header.Height)
	if pixels > maxPixels {
		return image.Config{}, fmt.Errorf("%w: %d x %d", TooManyPixels, header.Width, header.Height)
	}

	return header, nil
}
