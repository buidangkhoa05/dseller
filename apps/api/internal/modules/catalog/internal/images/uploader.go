// Package images checks the images that sellers upload.
package images

import (
	"context"
	"fmt"
	"io"
)

// Image describes an accepted image.
type Image struct {
	ContentType   string // "image/jpeg" or "image/png"
	Width, Height int    // as stored in the file; an EXIF rotation is not applied
	Size          int    // bytes
}

// Uploader checks images. It is safe to use from several goroutines. A server creates only one,
// because the limit on images that are decoded at the same time counts for each Uploader.
type Uploader struct {
	turns turns

	// decode is always decodePixels, except in tests.
	decode func(format, io.Reader) error
}

// New returns an Uploader.
func New() *Uploader {
	return &Uploader{turns: newTurns(), decode: decodePixels}
}

// Upload checks the image that content gives. An image that DSeller does not accept gives a
// Refusal; any other error says nothing about the image. Every error comes with an empty Image.
//
// The caller closes content and makes sure that it ends: a Read cannot be interrupted.
func (u *Uploader) Upload(ctx context.Context, content io.Reader) (Image, error) {
	data, err := read(content)
	if err != nil {
		return Image{}, err
	}

	format, err := findFormat(data)
	if err != nil {
		return Image{}, err
	}

	header, err := checkHeader(format, data)
	if err != nil {
		return Image{}, err
	}

	if err := u.checkPixelsInTurn(ctx, format, data); err != nil {
		return Image{}, err
	}

	return Image{
		ContentType: format.contentType,
		Width:       header.Width,
		Height:      header.Height,
		Size:        len(data),
	}, nil
}

// read stops one byte after the limit, which is enough to know that the file is too large.
func read(content io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(content, maxBytes+1))

	// Before the error: a file that is too large stays so, even if its last byte came with one.
	if len(data) > maxBytes {
		return nil, TooLarge
	}

	if err != nil {
		return nil, fmt.Errorf("read the image: %w", err)
	}

	return data, nil
}
