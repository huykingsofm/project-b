package zonelayer_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

func TestAMessageIsToldWithTheRealTimeOfItsTickByTheClock(t *testing.T) {
	zoneLayerState := zonelayer.NewState(1, 9).WithTickMs(50)
	zoneLayerState.SyncClock(1_800_000_000_000)
	for range 20 {
		zoneLayerState.AdvanceTick()
	}

	zoneLayerState.SendMessage(zonelayer.NewChatMessage(1, "hi", zoneLayerState.Tick()))

	told := zoneLayerState.TakeEvents()
	sent, ok := told[0].(event.ChatMessageSent)
	if len(told) != 1 || !ok || sent.SentAtUnixMs != 1_800_000_001_000 {
		t.Fatalf("told %+v, want the message sent 1 s after the clock was set", told)
	}
	copied := zoneLayerState.Clone().(*zonelayer.State)
	if copied.UnixMsAt(20) != 1_800_000_001_000 {
		t.Fatalf("the copy of the state gives %d for the tick 20", copied.UnixMsAt(20))
	}
}
