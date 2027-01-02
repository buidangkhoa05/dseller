package jobs

import "time"

const (
	// A server renews its claim five times before it ends, so that one slow answer or a short
	// network failure does not cost a job.
	lease         = 60 * time.Second
	renewInterval = 10 * time.Second
	renewLimit    = 5 * time.Second

	claimLimit  = 5 * time.Second
	recordLimit = 2 * time.Second
	recordPause = 2 * time.Second

	idlePause  = time.Second
	errorPause = 5 * time.Second
)

// times are the limits and pauses of a runner. Only tests use others than realTimes.
type times struct {
	lease         time.Duration // how long a claim is valid without a renewal
	renewInterval time.Duration // from the start of one renewal to the next
	renewLimit    time.Duration
	claimLimit    time.Duration // for the wait for a connection and both queries
	recordLimit   time.Duration // for one try
	recordPause   time.Duration // between two tries
	idlePause     time.Duration // after a look at the table that found no job
	errorPause    time.Duration // after one that failed
}

func realTimes() times {
	return times{
		lease:         lease,
		renewInterval: renewInterval,
		renewLimit:    renewLimit,
		claimLimit:    claimLimit,
		recordLimit:   recordLimit,
		recordPause:   recordPause,
		idlePause:     idlePause,
		errorPause:    errorPause,
	}
}
