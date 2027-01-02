package storage

import "time"

// Limits are the times that a test can change.
type Limits struct {
	Connect    time.Duration
	NoProgress time.Duration
	Operation  time.Duration
}

// NewWithLimits is New with other times.
func NewWithLimits(settings Settings, changed Limits) (*Store, error) {
	return newStore(settings, limits{
		connect:    changed.Connect,
		noProgress: changed.NoProgress,
		operation:  changed.Operation,
	})
}

// Limits returns the times that the store uses.
func (s *Store) Limits() Limits {
	return Limits{
		Connect:    s.limits.connect,
		NoProgress: s.limits.noProgress,
		Operation:  s.limits.operation,
	}
}
