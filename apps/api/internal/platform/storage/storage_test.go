//go:build integration

package storage_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/minio/minio-go/v7"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage/storagetest"
)

func save(t *testing.T, store *storage.Store, key string, file storage.File) {
	t.Helper()

	if err := store.Save(context.Background(), key, file); err != nil {
		t.Fatal(err)
	}
}

func requireFile(t *testing.T, store *storage.Store, key string, want storage.File) {
	t.Helper()

	got, err := store.Read(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}

	if !isSame(got, want) {
		t.Fatalf("got %d bytes of %q, want %d of %q",
			len(got.Content), got.ContentType, len(want.Content), want.ContentType)
	}
}

func requireMissing(t *testing.T, store *storage.Store, key string) {
	t.Helper()

	if _, err := store.Read(context.Background(), key); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestSavedFileIsReadBack(t *testing.T) {
	t.Parallel()
	store := openStore(t, storagetest.New(t))

	tests := map[string]storage.File{
		"nil content":     {ContentType: "image/png"},
		"empty":           randomFile(0),
		"one byte":        randomFile(1),
		"largest allowed": randomFile(16 << 20),
		"type with capitals and parameters": {
			ContentType: `Text/Plain; Charset="a  b"`,
			Content:     []byte("x"),
		},
		"already packed": {ContentType: "application/gzip", Content: []byte("\x1f\x8b\x08 not unpacked")},
	}

	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			save(t, store, key, file)
			requireFile(t, store, key, file)
		})
	}
}

// The server then refuses a file that changed on the way. The library can also leave the hash
// out, without an error.
func TestSaveSendsTheHashOfTheContent(t *testing.T) {
	t.Parallel()

	var sent atomic.Value
	receiving := newServer(t, asS3(func(_ http.ResponseWriter, r *http.Request) {
		sent.Store(r.Header.Get("X-Amz-Content-Sha256"))
	}))

	file := randomFile(1000)
	save(t, openStore(t, settingsFor(receiving.url)), key, file)

	if want := fmt.Sprintf("%x", sha256.Sum256(file.Content)); sent.Load() != want {
		t.Fatalf("got %v, want %s", sent.Load(), want)
	}
}

func TestSavingAgainReplacesTheFile(t *testing.T) {
	t.Parallel()
	store := openStore(t, storagetest.New(t))
	save(t, store, key, randomFile(1000))

	latest := storage.File{ContentType: "image/jpeg", Content: []byte("short")}
	save(t, store, key, latest)

	requireFile(t, store, key, latest)
}

func TestDelete(t *testing.T) {
	t.Parallel()
	store := openStore(t, storagetest.New(t))
	save(t, store, key, randomFile(10))

	for _, state := range []string{"existing", "missing"} {
		if err := store.Delete(context.Background(), key); err != nil {
			t.Fatalf("%s file: %v", state, err)
		}

		requireMissing(t, store, key)
	}
}

func TestKeyThatStartsAnotherKey(t *testing.T) {
	t.Parallel()
	store := openStore(t, storagetest.New(t))
	file := randomFile(10)
	save(t, store, "a/b/c", file)

	requireMissing(t, store, "a/b")

	if err := store.Delete(context.Background(), "a/b"); err != nil {
		t.Fatal(err)
	}

	requireFile(t, store, "a/b/c", file)
}

func TestMissingBucketIsNotAMissingFile(t *testing.T) {
	t.Parallel()
	settings := storagetest.New(t)
	settings.Bucket += "-missing"

	for name, operation := range operations(t, openStore(t, settings), randomFile(10)) {
		t.Run(name, func(t *testing.T) { requireFailure(t, operation(context.Background(), key)) })
	}
}

func TestWrongSecretKeyIsNotShown(t *testing.T) {
	t.Parallel()
	settings := storagetest.New(t)
	right := settings.SecretKey.Reveal()
	wrong := rand.Text()
	settings.SecretKey = storage.NewSecret(wrong)

	for name, operation := range operations(t, openStore(t, settings), randomFile(10)) {
		t.Run(name, func(t *testing.T) {
			err := operation(context.Background(), key)

			requireFailure(t, err)
			requireHidden(t, wrong, printed(err))
			requireHidden(t, right, printed(err))
		})
	}
}

// Another program can store a larger file than Save does.
func TestReadRefusesATooLargeFile(t *testing.T) {
	t.Parallel()
	settings := storagetest.New(t)
	content := make([]byte, storage.MaxFileSize+1)

	_, err := storagetest.Client(t, settings).PutObject(context.Background(), settings.Bucket, key,
		bytes.NewReader(content), int64(len(content)), minio.PutObjectOptions{})

	if err != nil {
		t.Fatal(err)
	}

	_, err = openStore(t, settings).Read(context.Background(), key)
	requireFailure(t, err)
}

func TestRefusedSaveLeavesTheEarlierFile(t *testing.T) {
	t.Parallel()
	store := openStore(t, storagetest.New(t))
	earlier := randomFile(10)
	save(t, store, key, earlier)

	tests := map[string]storage.File{
		"too large":         randomFile(storage.MaxFileSize + 1),
		"type is too long":  {ContentType: strings.Repeat("a", 9000), Content: []byte("x")},
		"type is not valid": {ContentType: "image/png ", Content: []byte("x")},
	}

	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			requireFailure(t, store.Save(context.Background(), key, file))
			requireFile(t, store, key, earlier)

			requireFailure(t, store.Save(context.Background(), otherKey, file))
			requireMissing(t, store, otherKey)
		})
	}
}

func TestManyFilesAtOnce(t *testing.T) {
	t.Parallel()
	store := openStore(t, storagetest.New(t))

	var group sync.WaitGroup
	for number := range 20 {
		group.Go(func() {
			name := fmt.Sprintf("file-%d", number)
			want := randomFile(100_000 + number)

			if err := store.Save(context.Background(), name, want); err != nil {
				t.Error(err)
			}

			got, err := store.Read(context.Background(), name)
			if err != nil || !isSame(got, want) {
				t.Errorf("%s came back changed: %v", name, err)
			}
		})
	}

	group.Wait()
}

func TestReadDuringSavesGivesOneWholeVersion(t *testing.T) {
	t.Parallel()
	store := openStore(t, storagetest.New(t))

	short, long := randomFile(100_000), randomFile(2_000_000)
	long.ContentType = "image/jpeg"
	save(t, store, key, short)

	var group sync.WaitGroup
	for number := range 8 {
		group.Go(func() {
			for round := range 5 {
				file := short
				if (number+round)%2 == 0 {
					file = long
				}

				if err := store.Save(context.Background(), key, file); err != nil {
					t.Error(err)
				}
			}
		})

		group.Go(func() {
			for range 5 {
				got, err := store.Read(context.Background(), key)
				if err != nil || (!isSame(got, short) && !isSame(got, long)) {
					t.Errorf("got %d bytes of %q, %v", len(got.Content), got.ContentType, err)
				}
			}
		})
	}

	group.Wait()
}

func TestNoAccessWithoutCredentials(t *testing.T) {
	t.Parallel()
	settings := storagetest.New(t)
	store := openStore(t, settings)
	file := randomFile(10)
	save(t, store, key, file)

	bucketURL := settings.Endpoint + "/" + settings.Bucket

	tests := map[string]struct{ method, url string }{
		"read":           {http.MethodGet, bucketURL + "/" + key},
		"ask about":      {http.MethodHead, bucketURL + "/" + key},
		"list":           {http.MethodGet, bucketURL + "?list-type=2"},
		"write":          {http.MethodPut, bucketURL + "/" + key},
		"write new file": {http.MethodPut, bucketURL + "/" + otherKey},
		"delete":         {http.MethodDelete, bucketURL + "/" + key},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if status := statusOf(t, test.method, test.url); status != http.StatusForbidden {
				t.Fatalf("got status %d", status)
			}
		})
	}

	requireFile(t, store, key, file)
	requireMissing(t, store, otherKey)
}

// statusOf sends a request without credentials.
func statusOf(t *testing.T, method, url string) int {
	t.Helper()

	request, err := http.NewRequestWithContext(context.Background(), method, url, strings.NewReader("x"))
	if err != nil {
		t.Fatal(err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()

	return response.StatusCode
}

func TestBrokenSaveLeavesTheEarlierFile(t *testing.T) {
	t.Parallel()
	settings := storagetest.New(t)
	store := openStore(t, settings)
	earlier := randomFile(10)
	save(t, store, key, earlier)

	throughProxy := settings
	throughProxy.Endpoint = newCuttingProxy(t, settings.Endpoint, 3_000_000)
	breaking := openStore(t, throughProxy)

	requireFailure(t, breaking.Save(context.Background(), key, randomFile(10_000_000)))
	requireFailure(t, breaking.Save(context.Background(), otherKey, randomFile(10_000_000)))

	requireFile(t, store, key, earlier)
	requireMissing(t, store, otherKey)
	requireNoParts(t, settings)

	// The proxy itself works, so the cut is the reason of the errors.
	save(t, breaking, otherKey, earlier)
	requireFile(t, store, otherKey, earlier)
}

func requireNoParts(t *testing.T, settings storage.Settings) {
	t.Helper()

	uploads := storagetest.Client(t, settings).ListIncompleteUploads(context.Background(), settings.Bucket, "", true)
	for upload := range uploads {
		t.Errorf("found a part of %q, %v", upload.Key, upload.Err)
	}
}

// newCuttingProxy forwards to the endpoint, but closes each connection after this number of
// bytes from the client.
func newCuttingProxy(t *testing.T, endpoint string, limit int64) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}

			go forwardAndCut(client, strings.TrimPrefix(endpoint, "http://"), limit)
		}
	}()

	return "http://" + listener.Addr().String()
}

func forwardAndCut(client net.Conn, address string, limit int64) {
	defer func() { _ = client.Close() }()

	server, err := net.Dial("tcp", address)
	if err != nil {
		return
	}
	defer func() { _ = server.Close() }()

	go func() { _, _ = io.Copy(client, server) }()

	_, _ = io.CopyN(server, client, limit)
}
