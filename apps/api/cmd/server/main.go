// Command server starts the DSeller backend.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/httpserver"
)

func main() {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           httpserver.New(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
