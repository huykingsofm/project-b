package sim

import "time"

// TickPeriodic is a state that says how long a tick of its own engine is. The engine of a state
// that does not is ticked at the period that the cluster runs with. A state keeps the period as
// data, so an engine made again from a checkpoint ticks as it did.
type TickPeriodic interface {
	TickPeriod() time.Duration
}
