package images

import "io"

// Decoder can replace the decoding in a test. It gets the content as the real decoder does, with
// all its limits, and the real decoder itself.
type Decoder func(content io.Reader, decode func() error) error

// NewWithDecoder is New with a replaced decoder.
func NewWithDecoder(files fileSaver, decoder Decoder) *Uploader {
	uploader := New(files)

	realDecode := uploader.decode
	uploader.decode = func(format format, content io.Reader) error {
		return decoder(content, func() error { return realDecode(format, content) })
	}

	return uploader
}
