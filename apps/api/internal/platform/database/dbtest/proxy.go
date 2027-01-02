//go:build integration

package dbtest

import (
	"bytes"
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

	target     string
	silent     atomic.Bool
	unanswered atomic.Pointer[string]

	opened atomic.Int64 // number of the latest connection
	dead   atomic.Int64 // the connections up to this number are silent for good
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

// SilenceOpenConnections makes the connections of this moment silent for good, without
// closing them. New ones work, as after a short failure of the network.
func (p *Proxy) SilenceOpenConnections() { p.dead.Store(p.opened.Load()) }

// LoseAnswersTo forwards the queries that contain this text, but drops the answers to them,
// and all later answers on the same connection. An empty text ends this for the
// connections that have not lost any. Open the client's pool with
// default_query_exec_mode=exec: otherwise pgx sends the text only to prepare the query, and
// loses that answer before the query runs.
func (p *Proxy) LoseAnswersTo(query string) { p.unanswered.Store(&query) }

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

		number := p.opened.Add(1)
		answers := &gate{proxy: p, number: number, to: client}
		queries := &gate{proxy: p, number: number, to: server, answers: answers}

		go forward(queries, client, server)
		go forward(answers, server, client)
	}
}

func forward(through *gate, from, to net.Conn) {
	defer func() { _ = to.Close() }()

	_, _ = io.Copy(through, from)
}

// gate is one direction of a connection. Once it has dropped something it stays
// shut, because the rest of the conversation would make no sense.
type gate struct {
	proxy   *Proxy
	number  int64 // of the connection
	to      io.Writer
	answers *gate // the other direction, for the queries of the client
	shut    atomic.Bool
}

func (g *gate) Write(data []byte) (int, error) {
	if g.proxy.silent.Load() || g.number <= g.proxy.dead.Load() {
		g.shut.Store(true)
	}

	if g.shut.Load() {
		return len(data), nil
	}

	if g.answers != nil && g.proxy.isUnanswered(data) {
		g.answers.shut.Store(true)
	}

	return g.to.Write(data)
}

func (p *Proxy) isUnanswered(data []byte) bool {
	query := p.unanswered.Load()

	return query != nil && *query != "" && bytes.Contains(data, []byte(*query))
}
