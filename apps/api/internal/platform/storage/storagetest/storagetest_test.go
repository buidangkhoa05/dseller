//go:build integration

package storagetest_test

import (
	"context"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage/storagetest"
)

func bucketExists(t *testing.T, settings storage.Settings) bool {
	t.Helper()

	exists, err := storagetest.Client(t, settings).BucketExists(context.Background(), settings.Bucket)
	if err != nil {
		t.Fatal(err)
	}

	return exists
}

func putFile(t *testing.T, settings storage.Settings, key string) {
	t.Helper()

	client, options := storagetest.Client(t, settings), minio.PutObjectOptions{}

	_, err := client.PutObject(context.Background(), settings.Bucket, key, strings.NewReader("x"), 1, options)
	if err != nil {
		t.Fatal(err)
	}
}

func TestBucketLivesAsLongAsItsTest(t *testing.T) {
	var settings storage.Settings

	t.Run("test with a bucket", func(t *testing.T) {
		settings = storagetest.New(t)
		if !bucketExists(t, settings) {
			t.Fatal("the bucket is missing")
		}

		putFile(t, settings, "left")
		putFile(t, settings, "left-behind/file")
	})

	if bucketExists(t, settings) {
		t.Fatal("the bucket is still there after its test")
	}
}

func TestBucketIsNotTheOneOfTheApplication(t *testing.T) {
	t.Setenv("S3_BUCKET", "application")

	if got := storagetest.New(t).Bucket; !strings.HasPrefix(got, "test-") {
		t.Fatalf("got the bucket %q", got)
	}
}
