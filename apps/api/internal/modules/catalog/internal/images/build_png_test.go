package images_test

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"slices"
)

const pngSignature = "\x89PNG\r\n\x1a\n"

// pngHeader has the fields of a PNG header. Its zero values are valid, except for the size and
// the depth.
type pngHeader struct {
	width, height                  uint32
	depth, color                   byte
	compression, filter, interlace byte
}

// greyHeader has one byte for each pixel.
func greyHeader(width, height uint32) pngHeader {
	return pngHeader{width: width, height: height, depth: 8}
}

func (h pngHeader) chunk() []byte {
	data := binary.BigEndian.AppendUint32(nil, h.width)
	data = binary.BigEndian.AppendUint32(data, h.height)
	data = append(data, h.depth, h.color, h.compression, h.filter, h.interlace)

	return pngChunk("IHDR", data)
}

// pngChunk has a correct checksum.
func pngChunk(kind string, data []byte) []byte {
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	chunk = append(chunk, kind...)
	chunk = append(chunk, data...)

	return binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
}

func pngFile(chunks ...[]byte) []byte {
	return append([]byte(pngSignature), slices.Concat(chunks...)...)
}

// blackPixels is the pixel data of an image with a greyHeader of this size.
func blackPixels(width, height int) []byte {
	return pngChunk("IDAT", compress(make([]byte, (width+1)*height)))
}

func compress(data []byte) []byte {
	var compressed bytes.Buffer

	// The default level takes three times as long for a large image.
	writer, err := zlib.NewWriterLevel(&compressed, zlib.BestSpeed)
	if err != nil {
		panic(err)
	}

	// A bytes.Buffer takes everything.
	_, _ = writer.Write(data)
	_ = writer.Close()

	return compressed.Bytes()
}

// blackPNG is complete and valid. The extra chunks come before the pixels.
func blackPNG(width, height int, extra ...[]byte) []byte {
	return pngFile(
		greyHeader(uint32(width), uint32(height)).chunk(),
		slices.Concat(extra...),
		blackPixels(width, height),
		pngChunk("IEND", nil),
	)
}
