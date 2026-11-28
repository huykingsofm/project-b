package delivery_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/delivery/deliverytest"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
)

func TestAStateWaitsForThePublishedCopyToReachTheTickThatWasAsked(t *testing.T) {
	store := stable.NewStateStore()
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, store, nil)
	deliverytest.PublishToy(store, toyEngine, 3, 30)
	c := connect(t, hub, playerOne)
	hub.Emit(toyEngine, 5, nil)
	receiveAs[delivery.TickFrame](t, c)

	hub.RequestState(c, toyEngine, 1, 4)
	receiveNothing(t, c) // the copy is at the tick 3

	deliverytest.PublishToy(store, toyEngine, 5, 50)
	ready := receiveAs[delivery.StateReady](t, c)
	if ready.Engine != toyEngine || ready.Generation != 1 || ready.Tick != 5 ||
		string(ready.View) != "50" {
		t.Fatalf("the state is %+v, want the copy of the tick 5, with 50", ready)
	}
}

func TestARequestWithAStaleGenerationOrTooFarAheadIsRefusedWithItsReason(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)
	hub.Emit(toyEngine, 5, nil)
	receiveAs[delivery.TickFrame](t, c)

	hub.RequestState(c, toyEngine, 99, 4)
	if refused := receiveAs[delivery.StateRefused](t, c); !errors.Is(
		refused.Reason, delivery.ErrStaleGeneration,
	) {
		t.Fatalf("the reason is %v, want a stale generation", refused.Reason)
	}
	hub.RequestState(c, toyEngine, 1, 5+10+1)
	if refused := receiveAs[delivery.StateRefused](t, c); !errors.Is(
		refused.Reason, delivery.ErrTooFarAhead,
	) {
		t.Fatalf("the reason is %v, want too far ahead", refused.Reason)
	}
}

func TestARepeatedRequestForTheSameGenerationIsAnsweredOnce(t *testing.T) {
	store := stable.NewStateStore()
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, store, nil)
	deliverytest.PublishToy(store, toyEngine, 2, 20)
	c := connect(t, hub, playerOne)
	hub.Emit(toyEngine, 2, nil)
	receiveAs[delivery.TickFrame](t, c)

	hub.RequestState(c, toyEngine, 1, 1)
	hub.RequestState(c, toyEngine, 1, 1)

	receiveAs[delivery.StateReady](t, c)
	receiveNothing(t, c)
}

func TestAStateThatIsNotReadyInTimeIsRefused(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), func(c *delivery.Config[string]) {
		c.StateWait = 20 * time.Millisecond
	})
	c := connect(t, hub, playerOne)
	hub.Emit(toyEngine, 5, nil)
	receiveAs[delivery.TickFrame](t, c)

	hub.RequestState(c, toyEngine, 1, 4) // no copy is ever published

	if refused := receiveAs[delivery.StateRefused](t, c); !errors.Is(
		refused.Reason, delivery.ErrStateTimedOut,
	) {
		t.Fatalf("the reason is %v, want a time out", refused.Reason)
	}
}

func TestAStateIsMadeForANewGenerationAfterAChannelOfTheStateWasAdded(t *testing.T) {
	store := stable.NewStateStore()
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, store, nil)
	deliverytest.PublishToy(store, toyEngine, 3, 30)
	c := connect(t, hub, playerOne)
	hub.Emit(toyEngine, 1, nil)
	receiveAs[delivery.TickFrame](t, c)
	hub.RequestState(c, toyEngine, 1, 0)
	receiveAs[delivery.StateReady](t, c)

	hub.Emit(toyEngine, 2, []sim.Event{deliverytest.Event{Listen: []deliverytest.Listening{{
		Claim: playerOne, Interests: []delivery.Interest{
			stateInterest(publicChannel), stateInterest(privateChannel),
		},
	}}}})
	receiveAs[delivery.TickFrame](t, c)
	second := receiveAs[delivery.Subscribed](t, c)
	hub.RequestState(c, toyEngine, 1, 1) // the old generation
	receiveAs[delivery.StateRefused](t, c)
	hub.RequestState(c, toyEngine, second.Generation, 2)

	if ready := receiveAs[delivery.StateReady](t, c); ready.Generation != 2 {
		t.Fatalf("the state is of the generation %d, want 2", ready.Generation)
	}
}

// A client that follows the protocol, whatever the moment it connects and however far behind the
// engine its published copy is, ends with the number of events that were emitted.
func TestAClientThatKeepsTheFramesAsksForAStateAndAppliesTheRestLosesNoEvent(t *testing.T) {
	for _, lag := range []int{0, 1, 3} {
		for _, connectAfter := range []int{0, 1, 7, 150, 399} {
			t.Run(fmt.Sprintf("lag %d, connects after %d", lag, connectAfter), func(t *testing.T) {
				runAClientThatConnectsAfter(t, connectAfter, lag)
			})
		}
	}
}

func runAClientThatConnectsAfter(t *testing.T, connectAfter, lag int) {
	t.Helper()
	const ticks = 400
	eventsAt := func(tick int) int { return (tick*7 + 3) % 4 }
	totalUpTo := make([]int64, ticks+1)
	for tick := 1; tick <= ticks; tick++ {
		totalUpTo[tick] = totalUpTo[tick-1] + int64(eventsAt(tick))
	}
	store := stable.NewStateStore()
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, store, nil)

	reached, stop := make(chan struct{}), make(chan struct{})
	finished := make(chan struct{})
	defer func() {
		close(stop)
		<-finished
	}()
	go func() { // the engine goes on ticking, with no events, after the ticks that count
		defer close(finished)
		for tick := 1; ; tick++ {
			select {
			case <-stop:
				return
			default:
			}
			var events []sim.Event
			if tick <= ticks {
				events = make([]sim.Event, eventsAt(tick))
				for i := range events {
					events[i] = toyEvent("event", publicKey)
				}
			}
			hub.Emit(toyEngine, uint64(tick), events)
			if published := tick - lag; published >= 1 {
				deliverytest.PublishToy(
					store, toyEngine, uint64(published), totalUpTo[min(published, ticks)],
				)
			}
			if tick == connectAfter {
				close(reached)
			}
			if tick%5 == 0 {
				time.Sleep(50 * time.Microsecond)
			}
		}
	}()
	if connectAfter > 0 {
		<-reached
	}

	c := hub.Open()
	if err := hub.Attach(c, []delivery.ClaimKey{playerOne}); err != nil {
		t.Fatal(err)
	}
	var (
		generation, lastTick, stateTick uint64
		kept                            []delivery.TickFrame
		total                           int64
		hasState, requested             bool
	)
	for !(hasState && lastTick >= ticks) {
		switch d := receive(t, c).(type) {
		case delivery.Subscribed:
			generation = d.Generation
		case delivery.TickFrame:
			if lastTick != 0 && d.Tick != lastTick+1 {
				t.Fatalf("a frame is missing: tick %d came after %d", d.Tick, lastTick)
			}
			lastTick = d.Tick
			switch {
			case !hasState:
				kept = append(kept, d)
				if !requested {
					requested = true
					hub.RequestState(c, toyEngine, generation, d.Tick-1)
				}
			case d.Tick > stateTick:
				total += eventsIn(d)
			}
		case delivery.StateReady:
			stateTotal, err := strconv.ParseInt(string(d.View), 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			total, stateTick, hasState = stateTotal, d.Tick, true
			for _, frame := range kept {
				if frame.Tick > d.Tick {
					total += eventsIn(frame)
				}
			}
		case delivery.StateRefused:
			t.Fatalf("the state was refused: %v", d.Reason)
		}
	}
	if total != totalUpTo[ticks] {
		t.Fatalf("the client counted %d events, %d were emitted", total, totalUpTo[ticks])
	}
}

func eventsIn(frame delivery.TickFrame) int64 {
	var n int64
	for _, block := range frame.Blocks {
		n += int64(len(block.Events))
	}
	return n
}
