package storage_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

func requireRequests(t *testing.T, server *server, want int64) {
	t.Helper()

	if got := server.requests.Swap(0); got != want {
		t.Fatalf("the server got %d requests, want %d", got, want)
	}
}

// A save to such a server must not count as saved, and its 404 is not a missing file.
func TestAnswerOfAnotherServer(t *testing.T) {
	statuses := []int{
		http.StatusOK, http.StatusNoContent, http.StatusFound, http.StatusNotFound,
		http.StatusServiceUnavailable,
	}

	for _, status := range statuses {
		other := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Last-Modified", "Sat, 02 Jan 2027 00:00:00 GMT")
			w.Header().Set("Location", "/elsewhere")
			w.WriteHeader(status)
			_, _ = io.WriteString(w, "a page")
		})

		store := openStore(t, settingsFor(other.url))
		want := fmt.Sprintf("the answer with status %d is not from S3 storage", status)

		for name, operation := range operations(t, store, randomFile(1000)) {
			t.Run(fmt.Sprint(status, " ", name), func(t *testing.T) {
				err := operation(context.Background(), key)

				requireFailure(t, err)
				requireRequests(t, other, 1)

				if !strings.Contains(err.Error(), want) {
					t.Fatalf("got %v, want %q", err, want)
				}
			})
		}
	}
}

func TestErrorAnswerOfS3IsNotRepeatedOrFollowed(t *testing.T) {
	tests := []struct {
		status int
		code   string
	}{
		{status: http.StatusMovedPermanently, code: "PermanentRedirect"},
		{status: http.StatusTemporaryRedirect, code: "TemporaryRedirect"},
		{status: http.StatusBadRequest, code: "AuthorizationHeaderMalformed"},
		{status: http.StatusBadRequest, code: "InvalidRegion"},
		{status: http.StatusForbidden, code: "AccessDenied"},
		{status: http.StatusInternalServerError, code: "InternalError"},
		{status: http.StatusServiceUnavailable, code: "SlowDown"},
	}

	target := newServer(t, asS3(func(http.ResponseWriter, *http.Request) {}))

	for _, test := range tests {
		refusing := newServer(t, asS3(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", target.url)
			w.Header().Set("X-Amz-Bucket-Region", "eu-west-1")
			w.WriteHeader(test.status)
			_, _ = fmt.Fprintf(w, "<Error><Code>%s</Code><Region>eu-west-1</Region></Error>", test.code)
		}))

		store := openStore(t, settingsFor(refusing.url))

		for name, operation := range operations(t, store, randomFile(1000)) {
			t.Run(test.code+" "+name, func(t *testing.T) {
				requireFailure(t, operation(context.Background(), key))
				requireRequests(t, refusing, 1)
				requireRequests(t, target, 0)
			})
		}
	}
}

// answerRaw sends the body as it is, with any other headers, and then closes the connection.
func answerRaw(headers, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		connection, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer func() { _ = connection.Close() }()

		_, _ = io.WriteString(connection, "HTTP/1.1 200 OK\r\nX-Amz-Request-Id: 1\r\n"+
			"Last-Modified: Sat, 02 Jan 2027 00:00:00 GMT\r\nContent-Type: image/png\r\n"+headers+"\r\n"+body)
	}
}

func TestReadNeverReturnsAShortenedFile(t *testing.T) {
	tooLarge := strconv.Itoa(storage.MaxFileSize + 1)

	tests := map[string]http.HandlerFunc{
		"stated length":              answerRaw("Content-Length: 100\r\n", "half"),
		"in chunks":                  answerRaw("Transfer-Encoding: chunked\r\n", "4\r\nhalf\r\n"),
		"no length":                  answerRaw("", "half"),
		"complete, but in chunks":    answerRaw("Transfer-Encoding: chunked\r\n", "4\r\nfull\r\n0\r\n\r\n"),
		"too large, without content": answerRaw("Content-Length: "+tooLarge+"\r\n", ""),
	}

	for name, answer := range tests {
		t.Run(name, func(t *testing.T) {
			store := openStore(t, settingsFor(newServer(t, answer).url))

			got, err := store.Read(context.Background(), key)

			requireFailure(t, err)

			if !isSame(got, storage.File{}) {
				t.Fatalf("got %q with the error", got.Content)
			}
		})
	}
}

// It shows that the raw answers above fail for their length, and not for another reason.
func TestReadOfAWholeRawAnswer(t *testing.T) {
	store := openStore(t, settingsFor(newServer(t, answerRaw("Content-Length: 4\r\n", "full")).url))

	got, err := store.Read(context.Background(), key)
	if err != nil || string(got.Content) != "full" {
		t.Fatalf("got %q, %v", got.Content, err)
	}
}

// With kept connections Go can repeat a read on a new one, and the limits add up. With
// compression it unpacks some files.
func TestRequestsAskForNoReuseAndNoCompression(t *testing.T) {
	var requests []*http.Request
	receiving := newServer(t, asS3(func(_ http.ResponseWriter, r *http.Request) {
		requests = append(requests, r)
	}))

	store := openStore(t, settingsFor(receiving.url))
	for _, operation := range operations(t, store, randomFile(10)) {
		_ = operation(context.Background(), key)
	}

	requireRequests(t, receiving, 3)

	for _, request := range requests {
		if !request.Close {
			t.Errorf("%s keeps its connection", request.Method)
		}

		if accepted := request.Header.Get("Accept-Encoding"); strings.Contains(accepted, "gzip") {
			t.Errorf("%s accepts %q", request.Method, accepted)
		}
	}
}

// Otherwise another server could take the place of the storage and receive the files.
func TestServerWithAnUnknownCertificateIsRefused(t *testing.T) {
	var requests atomic.Int64
	pretending := httptest.NewUnstartedServer(asS3(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	pretending.Config.ErrorLog = log.New(io.Discard, "", 0) // it reports each refusal
	pretending.StartTLS()
	t.Cleanup(pretending.Close)

	store := openStore(t, settingsFor(pretending.URL))

	for name, operation := range operations(t, store, randomFile(10)) {
		t.Run(name, func(t *testing.T) {
			err := operation(context.Background(), key)

			requireFailure(t, err)

			if !strings.Contains(err.Error(), "certificate") || requests.Load() != 0 {
				t.Fatalf("got %v after %d requests, want an error about the certificate", err, requests.Load())
			}
		})
	}
}
