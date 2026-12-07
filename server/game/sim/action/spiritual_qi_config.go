package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// zoneSpiritualQiPeriodMilliseconds is how often a zone makes the spiritual qi of the period, and
// shares what it holds by the demands of its zonelayers, which each ask once in the same period.
var zoneSpiritualQiPeriodMilliseconds = config.NewVar[int](
	"zone.spiritual_qi.period_milliseconds", config.Range(50, 600_000),
)

// spiritualQiPeriodTicks is the period of the spiritual qi in ticks of a zone whose tick is
// tickMs milliseconds long, at least one.
func spiritualQiPeriodTicks(configuration config.ReadOnlySnapshot, tickMs uint32) uint64 {
	return max(1, uint64(zoneSpiritualQiPeriodMilliseconds.Get(configuration))/
		uint64(max(tickMs, 1)))
}

// spiritualQiAbsorbedInPeriod is the units of spiritual qi that one point of enlightenment
// absorbs in a period of the ticks, the units being those of the points: a point of
// enlightenment absorbs a whole point in a second.
func spiritualQiAbsorbedInPeriod(enlightenment int32, periodTicks uint64, tickMs uint32) uint64 {
	return uint64(max(enlightenment, 0)) * state.PointUnits * periodTicks *
		uint64(state.LengthMs(tickMs)) / 1000
}
