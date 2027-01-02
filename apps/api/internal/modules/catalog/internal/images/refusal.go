package images

import (
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
)

// Refusal is the reason why an image cannot be used, as a code that the web app can translate.
// Get it with errors.Is, or with errors.AsType.
type Refusal string

// The codes do not change, because the web app knows them.
const (
	TooLarge         Refusal = "image_too_large"
	TooManyPixels    Refusal = "image_too_many_pixels"
	TypeNotSupported Refusal = "image_type_not_supported"
	Damaged          Refusal = "image_damaged"
)

func (r Refusal) Error() string { return string(r) }

// refusalFor turns an error of a decoder into a Refusal. Its message is only for the log. It is
// not wrapped: the decoders give io.ErrUnexpectedEOF for a cut file, and so does a broken upload,
// which is no refusal.
func refusalFor(err error) error {
	if isUnsupported(err) {
		return fmt.Errorf("%w: %v", TypeNotSupported, err)
	}

	return fmt.Errorf("%w: %v", Damaged, err)
}

// isUnsupported reports whether the file is valid as far as the decoder can tell, but of a rare
// kind that it cannot read.
func isUnsupported(err error) bool {
	_, isJPEG := errors.AsType[jpeg.UnsupportedError](err)
	_, isPNG := errors.AsType[png.UnsupportedError](err)

	return isJPEG || isPNG
}
