package router_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/router"
	"github.com/huykingsofm/project-b/platform/runtime/testkit"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
)

func TestWhatTheOutgoingChannelSendsTheIncomingChannelTakesAndNothingIsRefusedUntilEnd(
	t *testing.T,
) {
	in, out := router.NewChannel(1, 0)
	if out.StateID() != 1 {
		t.Fatalf("id = %v", out.StateID())
	}
	m := sim.NewActionMessage[*testkit.ToyState](1, onfail.Drop{})
	for range 10000 {
		if !out.Send(m) {
			t.Fatal("a message was refused")
		}
	}
	if got := in.In.TakeNow(); len(got) != 10000 || got[0] != m {
		t.Fatalf("the incoming channel gave %d messages, want 10000 of what was sent", len(got))
	}

	r := router.ReturnedMessage{Message: m, Reason: sim.DeliveryFailureRetired}
	if !out.SendBack(r) {
		t.Fatal("the returned message was refused")
	}
	if got := in.Back.TakeNow(); len(got) != 1 || got[0] != r {
		t.Fatalf("the incoming channel gave %v, want what came back", got)
	}

	in.Close()
	if out.Send(m) || out.SendBack(r) {
		t.Fatal("an engine that has ended took a message")
	}
}

func TestARouterSaysAnIDWithNoEngineIsNotStartedUntilItsEngineIsRetired(t *testing.T) {
	message := func(to sim.StateID) sim.Message {
		return sim.NewActionMessage(to, onfail.Drop{}, testkit.ToyAction{N: 1})
	}
	_, out := router.NewChannel(5, 4)
	rt := router.NewRouter()
	if reason, ok := rt.Deliver(message(5)); ok || reason != sim.DeliveryFailureNotStarted {
		t.Fatalf("an ID with no engine bounced as %v, %v", reason, ok)
	}
	rt.Register(out)
	rt.MarkRetired(5)
	for to, want := range map[sim.StateID]sim.DeliveryFailure{
		5: sim.DeliveryFailureRetired,
		6: sim.DeliveryFailureNotStarted,
	} {
		if reason, ok := rt.Deliver(message(to)); ok || reason != want {
			t.Errorf("a message to %d bounced as %v, %v; want %v", to, reason, ok, want)
		}
	}
}
