package images_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"slices"
)

// The markers that start the parts of a JPEG.
const (
	jpegStart          = "\xff\xd8"
	jpegEnd            = "\xff\xd9"
	markerBaseline     = 0xc0
	markerExtended     = 0xc1
	markerProgressive  = 0xc2
	markerLossless     = 0xc3
	markerArithmetic   = 0xc9
	markerHuffman      = 0xc4
	markerQuantization = 0xdb
	markerScan         = 0xda
	markerJFIF         = 0xe0
	markerEXIF         = 0xe1
	markerAdobe        = 0xee
)

// smallJPEG is a valid grey image.
func smallJPEG(width, height int) []byte {
	var file bytes.Buffer
	if err := jpeg.Encode(&file, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
		panic(err)
	}

	return file.Bytes()
}

// segment is a part of a JPEG with its marker and length.
func segment(marker byte, data []byte) []byte {
	part := binary.BigEndian.AppendUint16([]byte{0xff, marker}, uint16(len(data)+2))

	return append(part, data...)
}

// afterStart puts parts behind the first marker of a JPEG.
func afterStart(file []byte, parts ...[]byte) []byte {
	return slices.Concat(file[:len(jpegStart)], slices.Concat(parts...), file[len(jpegStart):])
}

// frame is the part that states the size, here with the given number of colour components.
func frame(marker, precision byte, width, height uint16, components int) []byte {
	data := []byte{precision}
	data = binary.BigEndian.AppendUint16(data, height)
	data = binary.BigEndian.AppendUint16(data, width)
	data = append(data, byte(components))

	for id := range components {
		const notSubsampled = 0x11
		data = append(data, byte(id+1), notSubsampled, 0)
	}

	return segment(marker, data)
}

func jfif() []byte {
	return segment(markerJFIF, []byte("JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00"))
}

// scanStart is the start of the pixel data, without any pixels.
func scanStart() []byte {
	return segment(markerScan, []byte{1, 1, 0, 0, 63, 0})
}

// progressive describes a JPEG that is stored in several scans. Each one visits the whole
// image, and an extra scan needs only a few bytes, so that a small file can take minutes.
type progressive struct {
	width, height uint16
	components    int
	hasAdobe      bool // states the colours of four components
	extraScans    int
}

func (p progressive) build() []byte {
	// A table has the number of codes of each length from 1 to 16, then their meanings.
	// Here the code 0 says that the brightness of a block does not change.
	noChange := append([]byte{0x00, 1}, make([]byte, 16)...)

	// The code 00 says that at least 16384 blocks have no details. 14 bits with the number of
	// further blocks follow.
	noDetails := append([]byte{0x10, 0, 2}, make([]byte, 14)...)
	noDetails = append(noDetails, 0xe0, 0x00)

	parts := [][]byte{[]byte(jpegStart)}
	if p.hasAdobe {
		parts = append(parts, segment(markerAdobe, []byte("Adobe\x00\x64\x00\x00\x00\x00\x00")))
	}

	parts = append(parts,
		segment(markerQuantization, append([]byte{0}, bytes.Repeat([]byte{1}, 64)...)),
		frame(markerProgressive, 8, p.width, p.height, p.components),
		segment(markerHuffman, noChange),
		segment(markerHuffman, noDetails),
		p.brightnessScan(),
		bytes.Repeat(p.detailsScan(), p.extraScans),
		[]byte(jpegEnd),
	)

	return slices.Concat(parts...)
}

func (p progressive) blocks() int {
	return ((int(p.width) + 7) / 8) * ((int(p.height) + 7) / 8)
}

func (p progressive) brightnessScan() []byte {
	start := []byte{byte(p.components)}
	for id := range p.components {
		start = append(start, byte(id+1), 0)
	}

	oneBitForEach := make([]byte, (p.blocks()*p.components+7)/8)

	return append(segment(markerScan, append(start, 0, 0, 0)), oneBitForEach...)
}

func (p progressive) detailsScan() []byte {
	const (
		run       = "\x3f\xfe" // the code 00 and the number 16382
		runLength = 16384 + 16382
	)

	runs := (p.blocks() + runLength - 1) / runLength

	return append(segment(markerScan, []byte{1, 1, 0, 1, 63, 0}), bytes.Repeat([]byte(run), runs)...)
}
