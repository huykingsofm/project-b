package delivery_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/delivery/deliverytest"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
)

func TestAnEngineThatRetiresIsLetGoOfByEveryConnectionThatListenedToIt(t *testing.T) {
	const otherEngine sim.StateID = 2
	otherChannel := delivery.Channel{Engine: otherEngine, Key: publicKey}
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, publicChannel, otherChannel)
	game.SetInterests(characterSix, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	both, onlyOne := connect(t, hub, playerOne), connect(t, hub, characterSix)
	receiveAs[delivery.Subscribed](t, both) // the second engine

	hub.EngineRetired(toyEngine)

	for name, c := range map[string]*delivery.Connection{"both": both, "only one": onlyOne} {
		if gone := receiveAs[delivery.Unsubscribed](t, c); gone.Engine != toyEngine {
			t.Fatalf("the connection %s was told %v, want %v", name, gone.Engine, toyEngine)
		}
	}
	hub.Emit(toyEngine, 1, nil)
	hub.Emit(otherEngine, 1, nil)
	if frame := receiveAs[delivery.TickFrame](t, both); frame.Engine != otherEngine {
		t.Fatalf("the connection that listens to both was given %v after the retire, want %v",
			frame.Engine, otherEngine)
	}
	receiveNothing(t, onlyOne)
}

func TestWhenTheHubStopsItHandlesWhatWasSentClosesEveryConnectionAndFreesItsClaims(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, publicChannel)
	hub, stop := deliverytest.StartHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)
	const ticks = 5
	for tick := uint64(1); tick <= ticks; tick++ {
		hub.Emit(toyEngine, tick, nil)
	}

	stop()

	select {
	case <-c.Done():
	default:
		t.Fatal("the connection was not closed when the hub stopped")
	}
	if c.Err() != delivery.ErrHubStopped {
		t.Fatalf("the reason is %v, want %v", c.Err(), delivery.ErrHubStopped)
	}
	if got := len(c.Out()); got != ticks {
		t.Fatalf("%d frames wait for the connection, want the %d that were sent before the stop",
			got, ticks)
	}
	if _, held := hub.Holder(playerOne); held {
		t.Fatal("the claim of a connection of a hub that stopped is still held")
	}
}

func TestAConnectionOpenedOrAttachedAfterTheHubStoppedIsRefused(t *testing.T) {
	game := deliverytest.NewGame()
	hub, stop := deliverytest.StartHub(t, game, stable.NewStateStore(), nil)
	early := hub.Open()
	stop()

	late := hub.Open()
	if late.Err() != delivery.ErrHubStopped {
		t.Fatalf("a connection opened after the stop has the reason %v", late.Err())
	}
	if err := hub.Attach(early, []delivery.ClaimKey{playerOne}); err != delivery.ErrHubStopped {
		t.Fatalf("a claim given after the stop gave %v, want %v", err, delivery.ErrHubStopped)
	}
	if _, held := hub.Holder(playerOne); held {
		t.Fatal("a claim was kept by a hub that stopped")
	}
	hub.Emit(toyEngine, 1, nil) // nothing waits for it, and it does not wait
	hub.RequestState(early, toyEngine, 1, 0)
}

func TestAStateAskedForByAConnectionThatWasClosedIsNeverGiven(t *testing.T) {
	store := stable.NewStateStore()
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, publicChannel)
	hub := deliverytest.RunHub(t, game, store, nil)
	deliverytest.PublishToy(store, toyEngine, 3, 30)
	c := connect(t, hub, playerOne)
	hub.Emit(toyEngine, 3, nil)
	receiveAs[delivery.TickFrame](t, c)
	hub.Close(c)

	hub.RequestState(c, toyEngine, 1, 0)

	receiveNothing(t, c)
}
