package storage

import (
	"net/http"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Store keeps files in one bucket. It is safe to use from several goroutines.
type Store struct {
	client *minio.Core
	bucket string
}

// New returns a Store for the bucket in the settings. It does not contact the server.
func New(settings Settings) (*Store, error) {
	client, err := newClient(settings, newTransport())
	if err != nil {
		return nil, err
	}

	return &Store{client: client, bucket: settings.Bucket}, nil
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
