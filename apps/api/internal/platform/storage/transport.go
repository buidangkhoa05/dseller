package storage

import "net/http"

func newTransport() *http.Transport {
	return &http.Transport{
		// Go would unpack some files.
		DisableCompression: true,

		// Go can repeat a read on a new connection after a dead one.
		DisableKeepAlives: true,
	}
}
