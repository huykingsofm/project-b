package state_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestTheRealTimeOfATickIsWorkedOutFromTheClockInTicksOfTheEngine(t *testing.T) {
	clock := state.Clock{UnixMs: 1_800_000_000_000, Tick: 100}
	for _, test := range []struct {
		tick   uint64
		tickMs uint32
		want   uint64
	}{
		{100, 50, 1_800_000_000_000},
		{120, 50, 1_800_000_001_000},
		{90, 50, 1_799_999_999_500},
		// a state that was told no length of tick counts a second
		{101, 0, 1_800_000_001_000},
	} {
		if got := clock.UnixMsAt(test.tick, test.tickMs); got != test.want {
			t.Fatalf("the tick %d of %d ms is %d, want %d", test.tick, test.tickMs, got, test.want)
		}
	}
	if got := (state.Clock{}).UnixMsAt(5, 50); got != 0 {
		t.Fatalf("a clock that was never set gives %d, want 0", got)
	}
}
