//go:build integration

// Package storagetest gives each integration test its own empty bucket.
package storagetest

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

// requestLimit covers making a bucket, and removing it with its files. It is long, because
// the storage server can be busy with other tests.
const requestLimit = 30 * time.Second

// New creates a bucket on the server in S3_ENDPOINT and returns the settings for it. When the
// test ends, the bucket is removed with its files. The test fails if a setting is missing.
// S3_BUCKET is not read: no test may touch the files of the application.
func New(t *testing.T) storage.Settings {
	t.Helper()

	settings := storage.Settings{
		Endpoint:  requireVariable(t, "S3_ENDPOINT"),
		Region:    requireVariable(t, "S3_REGION"),
		Bucket:    "test-" + strings.ToLower(rand.Text()),
		AccessKey: requireVariable(t, "S3_ACCESS_KEY"),
		SecretKey: storage.NewSecret(requireVariable(t, "S3_SECRET_KEY")),
	}

	client := Client(t, settings)
	makeBucket(t, client, settings)
	t.Cleanup(func() { removeBucket(t, client, settings.Bucket) })

	return settings
}

// Client returns a client of the S3 library, for what a Store cannot do.
func Client(t *testing.T, settings storage.Settings) *minio.Client {
	t.Helper()

	endpoint, err := url.Parse(settings.Endpoint)
	if err != nil {
		t.Fatalf("read the storage endpoint: %v", err)
	}

	options := &minio.Options{
		Creds:        credentials.NewStaticV4(settings.AccessKey, settings.SecretKey.Reveal(), ""),
		Secure:       endpoint.Scheme == "https",
		Region:       settings.Region,
		BucketLookup: minio.BucketLookupPath,
	}

	client, err := minio.New(endpoint.Host, options)
	if err != nil {
		t.Fatalf("create storage client: %v", err)
	}

	return client
}

func requireVariable(t *testing.T, name string) string {
	t.Helper()

	value := os.Getenv(name)
	if value == "" {
		t.Fatalf("%s is not set", name)
	}

	return value
}

func makeBucket(t *testing.T, client *minio.Client, settings storage.Settings) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
	defer cancel()

	options := minio.MakeBucketOptions{Region: settings.Region}
	if err := client.MakeBucket(ctx, settings.Bucket, options); err != nil {
		t.Fatalf("create test bucket: %v", err)
	}
}

// removeBucket has a context of its own: the one of the test has ended by then.
func removeBucket(t *testing.T, client *minio.Client, bucket string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
	defer cancel()

	for file := range client.ListObjects(ctx, bucket, minio.ListObjectsOptions{Recursive: true}) {
		if file.Err != nil {
			t.Errorf("list files of test bucket: %v", file.Err)
			return
		}

		if err := client.RemoveObject(ctx, bucket, file.Key, minio.RemoveObjectOptions{}); err != nil {
			t.Errorf("remove file of test bucket: %v", err)
			return
		}
	}

	if err := client.RemoveBucket(ctx, bucket); err != nil {
		t.Errorf("remove test bucket: %v", err)
	}
}
