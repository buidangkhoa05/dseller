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

// permanentError marks an error that will come back at every attempt.
type permanentError struct{ cause error }

func (e permanentError) Error() string { return e.cause.Error() }
func (e permanentError) Unwrap() error { return e.cause }

// Permanent marks an error of a handler as one that trying again cannot solve, such as a
// damaged file. The job is then failed at once. The text stays the same, the mark is also
// found in a wrapped error, and nil stays nil.
func Permanent(err error) error {
	if err == nil {
		return nil
	}

	return permanentError{cause: err}
}

// Handle registers the function that runs the jobs of one type. After an error or a panic
// the job is tried again, at most 3 times in all; see Permanent. Handle panics on an empty
// type, a nil function or a second function for a type, as http.ServeMux does.
//
// A job can run more than once, also after it did all its work: the server can stop, or
// lose the database, before it has recorded the result. Two runs can even overlap for a
// short time. So the function must be safe to repeat and reach the same end each time, for
// example by writing its result in one transaction, under a key from the job's data such
// as the ID of the import.
//
// The function must also
//   - return soon after its context ends. That happens when the server stops, or when it
//     lost the job to another server; what the function returns then is not recorded;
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
