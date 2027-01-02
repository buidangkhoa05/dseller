//go:build integration

package jobs_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
)

func TestHandlePanicsOnProgrammingMistakes(t *testing.T) {
	const taken = jobs.Type[string]("test.taken")
	nothing := func(context.Context, string) error { return nil }

	tests := map[string]struct {
		jobType jobs.Type[string]
		handle  func(context.Context, string) error
		want    string
	}{
		"empty type":     {"", nothing, "empty"},
		"nil handler":    {"test.nil", nil, "test.nil"},
		"second handler": {taken, nothing, "test.taken"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			handlers := jobs.Handlers{}
			jobs.Handle(handlers, taken, nothing)

			defer func() {
				if cause := fmt.Sprint(recover()); !strings.Contains(cause, test.want) {
					t.Fatalf("got panic %q, want one that names %q", cause, test.want)
				}
			}()

			jobs.Handle(handlers, test.jobType, test.handle)
		})
	}
}
