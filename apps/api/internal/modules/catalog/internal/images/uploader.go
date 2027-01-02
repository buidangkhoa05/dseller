// Package images checks the images that sellers upload, and keeps the good ones in storage.
package images

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

const keyPrefix = "catalog/images/"

// Image describes a stored image.
type Image struct {
	Key           string // random; the caller must keep it to find the image again
	ContentType   string // "image/jpeg" or "image/png"
	Width, Height int    // as stored in the file; an EXIF rotation is not applied
	Size          int    // bytes
}

// ErrStorage means that the image is good but could not be saved. The file may be in storage all
// the same, if only the answer was lost. The next try gets another key.
var ErrStorage = errors.New("storage failed")

// fileSaver is the part of storage.Store that an Uploader needs.
type fileSaver interface {
	Save(ctx context.Context, key string, file storage.File) error
}

// Uploader checks and stores images. It is safe to use from several goroutines. A server creates
// only one, because the limit on images that are decoded at the same time counts for each Uploader.
type Uploader struct {
	files fileSaver
	turns turns

	// decode is always decodePixels, except in tests.
	decode func(format, io.Reader) error
}

// New returns an Uploader that keeps the images in files.
func New(files fileSaver) *Uploader {
	return &Uploader{files: files, turns: newTurns(), decode: decodePixels}
}

// Upload checks the image that content gives, and stores it unchanged once every check has
// passed. An image that DSeller does not accept gives a Refusal, and a failed save ErrStorage,
// also when ctx ends during the save. Any other error means that the image could not be read or
// checked in time, and is not stored. Every error comes with an empty Image.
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

	key, err := u.save(ctx, storage.File{ContentType: format.contentType, Content: data})
	if err != nil {
		return Image{}, err
	}

	return Image{
		Key:         key,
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

func (u *Uploader) save(ctx context.Context, file storage.File) (string, error) {
	// Storage allows only small letters in a key.
	key := keyPrefix + strings.ToLower(rand.Text())

	if err := u.files.Save(ctx, key, file); err != nil {
		return "", fmt.Errorf("%w: %w", ErrStorage, err)
	}

	return key, nil
}
