package state

import "time"

// PeriodOf is how long a tick is, for a length in milliseconds that a state keeps: 0 when the state
// was told none, and then its engine is ticked at the period that the cluster runs with.
func PeriodOf(milliseconds uint32) time.Duration {
	return time.Duration(milliseconds) * time.Millisecond
}

// LengthMs is how many milliseconds a tick is, for what is told in time to be worked out in ticks:
// a state that was told none counts a tick as a second, so that what is told in seconds is the same
// as what is told in ticks.
func LengthMs(milliseconds uint32) int64 {
	if milliseconds == 0 {
		return 1000
	}
	return int64(milliseconds)
}
