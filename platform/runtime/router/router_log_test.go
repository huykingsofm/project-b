package router_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/router"
	"github.com/huykingsofm/project-b/platform/runtime/testkit"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/shared/logging"
)

func TestReturnLogsAWarningWhenTheSenderIsGone(t *testing.T) {
	finish := testkit.RecordLogs(t)
	rt := router.NewRouter()
	m := sim.NewActionMessage[*testkit.ToyState](1, onfail.Drop{}).Stamp(sim.Header{From: 9})
	rt.Return(m, sim.DeliveryFailureRetired)
	entries := finish()

	if len(entries) != 1 || entries[0].Level != logging.LevelWarn {
		t.Fatalf("entries %+v, want one warning", entries)
	}
}

func TestAMessageForAnEngineThatEndedWhileTheRouterFoundItBouncesAsRetired(t *testing.T) {
	in, out := router.NewChannel(5, 0)
	rt := router.NewRouter()
	rt.Register(out)
	if reason, ok := rt.Deliver(testkit.ToyMessage(5, 1)); !ok {
		t.Fatalf("the first message was refused: %v", reason)
	}
	in.Close() // the engine retires, and the router has not been told yet
	reason, ok := rt.Deliver(testkit.ToyMessage(5, 2))
	if ok || reason != sim.DeliveryFailureRetired {
		t.Fatalf("the second message: %v, %v, want it bounced as retired", reason, ok)
	}
	// an engine that is not there is another refusal
	reason, ok = rt.Deliver(testkit.ToyMessage(9, 3))
	if ok || reason != sim.DeliveryFailureNotStarted {
		t.Fatalf("a message for an engine that is not there: %v, %v", reason, ok)
	}
}

func TestManyMessagesThatWaitForAnEngineAreAllKeptAndLoggedOnceAsAWarning(t *testing.T) {
	finish := testkit.RecordLogs(t)
	in, out := router.NewChannel(5, 2)
	rt := router.NewRouter()
	rt.Register(out)
	for seq := uint64(1); seq <= 6; seq++ {
		if reason, ok := rt.Deliver(testkit.ToyMessage(5, seq)); !ok {
			t.Fatalf("the message %d was refused: %v", seq, reason)
		}
	}
	entries := finish()

	if got := len(in.In.TakeNow()); got != 6 {
		t.Fatalf("%d messages wait, want 6", got)
	}
	if len(entries) != 1 || entries[0].Level != logging.LevelWarn {
		t.Fatalf("entries %+v, want one warning", entries)
	}
	if engine, _ := testkit.LogField(entries[0], "engine"); engine != sim.StateID(5) {
		t.Fatalf("the warning says the engine is %v, want 5", engine)
	}
}
