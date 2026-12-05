package state

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Clock ties a tick of an engine to the real time: at the tick Tick it was UnixMs milliseconds
// since 1970 (Unix time). An engine has no clock of its own; what is outside the game sends it the
// real time from time to time (a command), and the engine keeps it in its state, so a replay reads
// the same time. The time of any tick is worked out from it, in the ticks of the engine. A clock
// that was never set has UnixMs 0.
type Clock struct {
	UnixMs uint64
	Tick   uint64
}

// UnixMsAt is the real time of a tick, in milliseconds since 1970, in ticks of `milliseconds`: 0
// when the clock was never set. It is what a time is told to a client as (R9).
func (clock Clock) UnixMsAt(tick uint64, milliseconds uint32) uint64 {
	if clock.UnixMs == 0 {
		return 0
	}
	length := uint64(LengthMs(milliseconds))
	if tick >= clock.Tick {
		return clock.UnixMs + (tick-clock.Tick)*length
	}
	return clock.UnixMs - min((clock.Tick-tick)*length, clock.UnixMs)
}

// DecodeClock reads what Clock.Encode wrote, of the data version given.
func DecodeClock(reader *binary.Reader, _ codec.Version) Clock {
	return Clock{UnixMs: reader.Uvarint(), Tick: reader.Uvarint()}
}

// Encode writes the clock: the real time and its tick.
func (clock Clock) Encode(writer *binary.Writer) {
	writer.Uvarint(clock.UnixMs)
	writer.Uvarint(clock.Tick)
}

// Hash adds the clock to the hash.
func (clock Clock) Hash(hasher *sim.Hasher) {
	hasher.U64(clock.UnixMs)
	hasher.U64(clock.Tick)
}
