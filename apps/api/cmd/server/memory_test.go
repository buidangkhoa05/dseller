package main

import (
	"math"
	"runtime/debug"
	"testing"
)

// plannedLimit is written again here, so that a change of the real one does not go unnoticed.
const plannedLimit = 2_200_000_000

// useMemoryLimit sets the limit of the whole test process until the test ends. So a test that
// uses it must not run in parallel with others.
func useMemoryLimit(t *testing.T, bytes int64) {
	t.Helper()

	before := debug.SetMemoryLimit(bytes)
	t.Cleanup(func() { debug.SetMemoryLimit(before) })
}

// currentMemoryLimit only reads: a negative value changes nothing.
func currentMemoryLimit() int64 { return debug.SetMemoryLimit(-1) }

func TestLimitMemory(t *testing.T) {
	tests := map[string]struct{ before, want int64 }{
		"no limit":       {before: math.MaxInt64, want: plannedLimit},
		"a lower limit":  {before: 1_000_000_000, want: 1_000_000_000},
		"a higher limit": {before: 4_000_000_000, want: 4_000_000_000},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			useMemoryLimit(t, test.before)

			limitMemory()

			if got := currentMemoryLimit(); got != test.want {
				t.Errorf("got %d, want %d", got, test.want)
			}
		})
	}
}
