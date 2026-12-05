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

// RoundedPerTick is how many units a thing that goes `perSecond` units a second goes in a tick of
// `milliseconds`, rounded to the nearest unit with a half rounded up. It is worked out in integers,
// so every machine, and the client, rounds the same way (R9). A speed below 0 is 0.
func RoundedPerTick(perSecond int32, milliseconds uint32) int32 {
	if perSecond <= 0 {
		return 0
	}
	return int32((int64(perSecond)*LengthMs(milliseconds) + 500) / 1000)
}

// MillisecondsLeft is how many milliseconds are left from the tick to atTick, in ticks of
// `milliseconds`: 0 when atTick has come. It is what a time that is kept as a tick of one engine is
// carried as to another (Character.Leave).
func MillisecondsLeft(atTick, tick uint64, milliseconds uint32) uint64 {
	if atTick <= tick {
		return 0
	}
	return (atTick - tick) * uint64(LengthMs(milliseconds))
}

// TickAfter is the first tick, from the tick, by which `left` milliseconds have passed in ticks of
// `milliseconds`: rounded up, so a time that is carried never ends early (Character.Arrive).
func TickAfter(left, tick uint64, milliseconds uint32) uint64 {
	length := uint64(LengthMs(milliseconds))
	return tick + (left+length-1)/length
}
