package storage

import (
	"errors"
	"fmt"
	"regexp"
)

const maxKeyLength = 200

var (
	validKey = regexp.MustCompile(`^[a-z0-9_-]+(/[a-z0-9_-]+)*$`)

	// Printable ASCII without a space at either end. HTTP or the S3 library would change
	// other types without an error.
	validContentType = regexp.MustCompile(`^[!-~]([ -~]*[!-~])?$`)
)

func checkKey(key string) error {
	if len(key) > maxKeyLength {
		return fmt.Errorf("the key has %d characters, more than the limit of %d", len(key), maxKeyLength)
	}

	if !validKey.MatchString(key) {
		return errors.New("a key has only a-z, 0-9, - and _, in parts separated by single /")
	}

	return nil
}

func checkFile(file File) error {
	if err := checkSize(int64(len(file.Content))); err != nil {
		return err
	}

	if !validContentType.MatchString(file.ContentType) {
		return errors.New("the content type is empty, or has a character or a space that HTTP does not keep")
	}

	return nil
}

func checkSize(size int64) error {
	if size > MaxFileSize {
		return fmt.Errorf("the file has %d bytes, more than the limit of %d", size, MaxFileSize)
	}

	return nil
}
