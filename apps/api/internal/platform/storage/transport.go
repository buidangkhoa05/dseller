package storage

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

func newTransport(limits limits) http.RoundTripper {
	dialer := &net.Dialer{Timeout: limits.connect}

	// Not a copy of http.DefaultTransport, which would use a proxy from the environment.
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			connection, err := dialer.DialContext(ctx, network, address)
			if err != nil {
				return nil, err
			}

			return &impatientConn{Conn: connection, patience: limits.noProgress}, nil
		},

		// Go would unpack some files.
		DisableCompression: true,

		// Go can repeat a read on a new connection after a dead one.
		DisableKeepAlives: true,
	}

	return onlyS3{next: transport}
}

// onlyS3 refuses answers without the request ID that S3 always sends. Without this check,
// a save to any web server that answers 200 would count as saved, and a 404 of it would
// look like a missing file.
type onlyS3 struct{ next http.RoundTripper }

func (t onlyS3) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := t.next.RoundTrip(request)
	if err != nil {
		return nil, err
	}

	if response.Header.Get("X-Amz-Request-Id") == "" {
		_ = response.Body.Close()
		return nil, fmt.Errorf("the answer with status %d is not from S3 storage", response.StatusCode)
	}

	return response, nil
}

// impatientConn fails when nothing is sent or received for a while. Every read and write
// starts the time again for both directions, because a server that takes a large file says
// nothing meanwhile.
type impatientConn struct {
	net.Conn
	patience time.Duration
}

func (c *impatientConn) Read(data []byte) (int, error) {
	if err := c.extend(); err != nil {
		return 0, err
	}

	return c.Conn.Read(data)
}

func (c *impatientConn) Write(data []byte) (int, error) {
	if err := c.extend(); err != nil {
		return 0, err
	}

	return c.Conn.Write(data)
}

func (c *impatientConn) extend() error {
	return c.SetDeadline(time.Now().Add(c.patience))
}
