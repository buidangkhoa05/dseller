//go:build integration

// Package logtest records what a test's subject logs.
package logtest

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"sync"
	"testing"
)

// Recorder keeps the log lines written so far. It is safe for concurrent use.
type Recorder struct {
	mu   sync.Mutex
	text bytes.Buffer
}

// New returns a logger that writes JSON to the recorder.
func New() (*slog.Logger, *Recorder) {
	recorder := &Recorder{}

	return slog.New(slog.NewJSONHandler(recorder, nil)), recorder
}

func (r *Recorder) Write(line []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.text.Write(line)
}

// Text returns everything that was logged.
func (r *Recorder) Text() string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.text.String()
}

// Lines returns the fields of each log line with this message.
func (r *Recorder) Lines(t *testing.T, message string) []map[string]any {
	t.Helper()

	var matching []map[string]any
	for line := range bytes.Lines([]byte(r.Text())) {
		var fields map[string]any
		if err := json.Unmarshal(line, &fields); err != nil {
			t.Fatalf("read log line %s: %v", line, err)
		}

		if fields[slog.MessageKey] == message {
			matching = append(matching, fields)
		}
	}

	return matching
}
