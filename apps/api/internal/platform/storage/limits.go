package storage

import "time"

// limits end an operation whose server is gone, silent or too slow. Silence from the start
// costs connect and noProgress together, which must stay below 10 seconds.
type limits struct {
	connect    time.Duration // includes finding the address
	noProgress time.Duration // without any byte sent or received
	operation  time.Duration // everything together
}

// realLimits are the limits of New. Only tests use others.
var realLimits = limits{
	connect:    4 * time.Second,
	noProgress: 5 * time.Second,
	operation:  30 * time.Second,
}
