package jobs

import (
	"context"
	"encoding/json"
	"fmt"
)

// Handlers holds one handler for each job type. Fill it with Handle.
type Handlers map[string]handler

// handler reads the stored data and does the work.
type handler func(ctx context.Context, data []byte) error

// Handle registers the function that runs the jobs of one type. An error or a panic
// marks the job as failed. Handle panics on an empty type, a nil function or a second
// function for a type, as http.ServeMux does.
//
// The function must
//   - return soon after its context ends, which happens when the server stops;
//   - limit the time of every external call: the runner sets no limit for a job, and
//     two jobs that hang stop all others;
//   - not start goroutines that can panic: nothing can catch that, and it ends the server.
//
// Its error text is stored in the job table, and never logged.
func Handle[D any](handlers Handlers, jobType Type[D], handle func(context.Context, D) error) {
	name := string(jobType)
	if name == "" {
		panic("jobs: the job type is empty")
	}

	if handle == nil {
		panic("jobs: no function to handle " + name)
	}

	if _, taken := handlers[name]; taken {
		panic("jobs: a second handler for " + name)
	}

	handlers[name] = func(ctx context.Context, encoded []byte) error {
		var data D
		if err := json.Unmarshal(encoded, &data); err != nil {
			return fmt.Errorf("read job data: %w", err)
		}

		return handle(ctx, data)
	}
}
