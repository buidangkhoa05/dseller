package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const (
	maxDataBytes = 64 * 1024

	// replacement is U+FFFD, the sign for text that could not be read.
	replacement = "\uFFFD"
)

// Type is the name of a kind of job and ties it to the data D that its handler gets:
//
//	const ReadFile jobs.Type[ReadFileData] = "importer.read_file"
//
// The data is stored as JSON. Use a struct with int64 or string fields: a
// map[string]any loses digits of large numbers. Invalid UTF-8 becomes U+FFFD.
type Type[D any] string

// Queryer is a pgx.Tx, or a pool.
type Queryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Add stores a job and returns its ID. With a transaction, the job exists only once
// that is committed. The data is limited to 64 KB, so put IDs in it, not files. No
// error of Add contains the data.
func Add[D any](ctx context.Context, db Queryer, jobType Type[D], data D) (int64, error) {
	if jobType == "" {
		return 0, errors.New("add job: the type is empty")
	}

	encoded, err := encode(data)
	if err != nil {
		return 0, fmt.Errorf("add job %s: %w", jobType, err)
	}

	const insert = "INSERT INTO jobs.job (type, data) VALUES ($1, $2) RETURNING id"

	var id int64
	if err := db.QueryRow(ctx, insert, string(jobType), encoded).Scan(&id); err != nil {
		return 0, fmt.Errorf("add job %s: %w", jobType, err)
	}

	return id, nil
}

func encode(data any) ([]byte, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		// The cause is left out: it can repeat the data.
		return nil, fmt.Errorf("%T cannot be written as JSON", data)
	}

	// json.Marshal checks only strings, not what a type's own MarshalJSON returns.
	encoded = bytes.ToValidUTF8(encoded, []byte(replacement))
	if len(encoded) > maxDataBytes {
		return nil, fmt.Errorf("the data has %d bytes of JSON, more than %d", len(encoded), maxDataBytes)
	}

	return encoded, nil
}
