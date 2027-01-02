package main

import (
	"math"
	"runtime/debug"
)

// memoryLimit is the memory that Go aims for. Each server process gets 2.5 GB: the rest is for
// what Go does not count and for short peaks. It is a target, not a wall: memory that is really
// in use can go over it. Two images that are decoded at once can need 1.9 GB.
const memoryLimit = 2_200_000_000 // bytes

// limitMemory makes Go give free memory back before the process gets too large. Without a limit,
// Go keeps it, and the process can need more than it gets.
//
// A limit from the variable GOMEMLIMIT stays. GOMEMLIMIT=off does not switch the limit off,
// because Go reports it like a missing one. A very high value does, such as 1TiB.
func limitMemory() {
	const onlyRead = -1

	isLimited := debug.SetMemoryLimit(onlyRead) != math.MaxInt64
	if !isLimited {
		debug.SetMemoryLimit(memoryLimit)
	}
}
