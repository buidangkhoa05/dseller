package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MaxFileSize is a technical limit, 16 MiB, because files are held in memory as a whole.
const MaxFileSize = 16 << 20

// ErrNotFound means that storage answered and has no file under the key.
var ErrNotFound = errors.New("file not found")

// File is a file with its content type, such as "image/png".
type File struct {
	ContentType string
	Content     []byte
}

// Store keeps files in one bucket. It is safe to use from several goroutines.
//
// Each operation is one request that ends within the limits of this package, or earlier with
// its context. context.DeadlineExceeded does not show whose limit it was: a caller that must
// know checks its own ctx.Err().
type Store struct {
	client *minio.Core
	bucket string
	limits limits
}

// New returns a Store for the bucket in the settings. It does not contact the server.
func New(settings Settings) (*Store, error) {
	return newStore(settings, realLimits)
}

func newStore(settings Settings, limits limits) (*Store, error) {
	client, err := newClient(settings, newTransport(limits))
	if err != nil {
		return nil, err
	}

	return &Store{client: client, bucket: settings.Bucket, limits: limits}, nil
}

// Save stores the file under the key, or replaces the one that is there. The server stores
// all of it or nothing. After an error it may still have stored it, if only its answer was
// lost: treat the file as not saved, and use a new key for the next try.
func (s *Store) Save(ctx context.Context, key string, file File) error {
	if err := checkKey(key); err != nil {
		return fmt.Errorf("save file %q: %w", key, err)
	}

	if err := checkFile(file); err != nil {
		return fmt.Errorf("save file %q: %w", key, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.limits.operation)
	defer cancel()

	hash := sha256.Sum256(file.Content)
	options := minio.PutObjectOptions{
		ContentType: file.ContentType,
		// Despite its name, this only turns off sending the content in signed chunks. The
		// server still gets the hash below and refuses a content that does not match it.
		DisableContentSha256: true,
	}

	_, err := s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(file.Content), int64(len(file.Content)),
		"", hex.EncodeToString(hash[:]), options)

	if err != nil {
		return fmt.Errorf("save file %q: %w", key, err)
	}

	return nil
}

// Read returns the file under the key, or ErrNotFound.
func (s *Store) Read(ctx context.Context, key string) (File, error) {
	if err := checkKey(key); err != nil {
		return File{}, fmt.Errorf("read file %q: %w", key, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.limits.operation)
	defer cancel()

	body, info, _, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return File{}, fmt.Errorf("read file %q: %w", key, readError(err))
	}
	defer func() { _ = body.Close() }()

	content, err := readContent(body, info.Size)
	if err != nil {
		return File{}, fmt.Errorf("read file %q: %w", key, err)
	}

	return File{ContentType: info.ContentType, Content: content}, nil
}

// Delete removes the file under the key. It is no error if there is none.
func (s *Store) Delete(ctx context.Context, key string) error {
	if err := checkKey(key); err != nil {
		return fmt.Errorf("delete file %q: %w", key, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.limits.operation)
	defer cancel()

	err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("delete file %q: %w", key, err)
	}

	return nil
}

func readError(err error) error {
	if minio.ToErrorResponse(err).Code == minio.NoSuchKey {
		return ErrNotFound
	}

	return err
}

// readContent needs the size that the server states, which is -1 if it states none. Without
// it, a connection that breaks early would look like the end of the file.
func readContent(body io.Reader, size int64) ([]byte, error) {
	if size < 0 {
		return nil, errors.New("storage did not state the size of the file")
	}

	if err := checkSize(size); err != nil {
		return nil, err
	}

	content := make([]byte, size)
	if _, err := io.ReadFull(body, content); err != nil {
		return nil, err
	}

	return content, nil
}

// newClient is set up so that each operation is exactly one request.
func newClient(settings Settings, transport http.RoundTripper) (*minio.Core, error) {
	endpoint, err := parseEndpoint(settings.Endpoint)
	if err != nil {
		return nil, err
	}

	client, err := minio.NewCore(endpoint.Host, &minio.Options{
		Creds:        credentials.NewStaticV4(settings.AccessKey, settings.SecretKey.Reveal(), ""),
		Secure:       endpoint.Scheme == "https",
		Transport:    transport,
		Region:       settings.Region, // without it, the library first asks the server
		BucketLookup: minio.BucketLookupPath,
		MaxRetries:   1, // one try; the caller decides about another one
	})

	if err != nil {
		// Its error repeats a part of the endpoint.
		return nil, errEndpoint
	}

	return client, nil
}
