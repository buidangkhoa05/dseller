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
