//go:build integration

package dbtest

import (
	"io"
	"net"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Proxy stands between a client and the test server, and can fall silent like a
// database that is gone without closing its connections.
type Proxy struct {
	// URL reaches the test database through the proxy.
	URL string

	target string
	silent atomic.Bool
}

// NewProxy starts a proxy to the pool's database. It ends with the test.
func NewProxy(t *testing.T, pool *pgxpool.Pool) *Proxy {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start proxy: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	proxied, err := url.Parse(pool.Config().ConnString())
	if err != nil {
		t.Fatalf("read test database URL: %v", err)
	}

	proxy := &Proxy{target: proxied.Host}
	proxied.Host = listener.Addr().String()
	proxy.URL = proxied.String()

	go proxy.accept(listener)

	return proxy
}

// SetSilent makes the proxy drop everything it receives, without closing any
// connection, or forward it again.
func (p *Proxy) SetSilent(silent bool) { p.silent.Store(silent) }

func (p *Proxy) accept(listener net.Listener) {
	for {
		client, err := listener.Accept()
		if err != nil {
			return
		}

		server, err := net.Dial("tcp", p.target)
		if err != nil {
			_ = client.Close()
			continue
		}

		go p.forward(server, client)
		go p.forward(client, server)
	}
}

func (p *Proxy) forward(to, from net.Conn) {
	defer func() { _ = to.Close() }()

	_, _ = io.Copy(&gate{proxy: p, to: to}, from)
}

// gate is one direction of a connection. Once it has dropped something it stays
// shut, because the rest of the conversation would make no sense.
type gate struct {
	proxy *Proxy
	to    io.Writer
	shut  bool
}

func (g *gate) Write(data []byte) (int, error) {
	if g.proxy.silent.Load() {
		g.shut = true
	}

	if g.shut {
		return len(data), nil
	}

	return g.to.Write(data)
}
