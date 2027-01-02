package images

import (
	"image"
	"image/jpeg"
	"image/png"
	"io"
)

// The limits for an image: these two and the formats below. They are DSeller's own safety
// limits, not marketplace rules, which come from the templates of each marketplace.
const (
	maxBytes  = 10_000_000
	maxPixels = 40_000_000
)

// format is a kind of image. Its functions are called directly: image.Decode would accept
// every format that any package in the program has registered.
type format struct {
	contentType  string
	start        string // the first bytes of every such file
	decodeHeader func(io.Reader) (image.Config, error)
	decode       func(io.Reader) (image.Image, error)
}

var acceptedFormats = []format{
	{
		contentType:  "image/jpeg",
		start:        "\xff\xd8\xff",
		decodeHeader: jpeg.DecodeConfig,
		decode:       jpeg.Decode,
	},
	{
		contentType:  "image/png",
		start:        "\x89PNG\r\n\x1a\n",
		decodeHeader: png.DecodeConfig,
		decode:       png.Decode,
	},
}
