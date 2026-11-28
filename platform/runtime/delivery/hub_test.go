package delivery_test

import (
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/delivery/deliverytest"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
)

const toyEngine sim.StateID = 1

var (
	publicKey      = delivery.ChannelKey{Kind: 1}
	privateKey     = delivery.ChannelKey{Kind: 2, ID: 7}
	publicChannel  = delivery.Channel{Engine: toyEngine, Key: publicKey}
	privateChannel = delivery.Channel{Engine: toyEngine, Key: privateKey}
)

func stateInterest(channel delivery.Channel) delivery.Interest {
	return delivery.Interest{Channel: channel, CarriesState: true}
}

// connect opens a connection, gives it the claim, and waits for the engine to be told to it.
func connect(
	t *testing.T, hub *delivery.Hub[string], claim delivery.ClaimKey,
) *delivery.Connection {
	t.Helper()
	c := hub.Open()
	if err := hub.Attach(c, []delivery.ClaimKey{claim}); err != nil {
		t.Fatal(err)
	}
	receiveAs[delivery.Subscribed](t, c)
	return c
}

func receive(t *testing.T, c *delivery.Connection) delivery.Delivery {
	t.Helper()
	select {
	case d := <-c.Out():
		return d
	case <-time.After(5 * time.Second):
		t.Fatal("nothing was given to the connection")
		return nil
	}
}

func receiveAs[D delivery.Delivery](t *testing.T, c *delivery.Connection) D {
	t.Helper()
	d := receive(t, c)
	got, ok := d.(D)
	if !ok {
		var want D
		t.Fatalf("the connection was given %T, want %T", d, want)
	}
	return got
}

func receiveNothing(t *testing.T, c *delivery.Connection) {
	t.Helper()
	select {
	case d := <-c.Out():
		t.Fatalf("the connection was given %T %+v, want nothing", d, d)
	case <-time.After(50 * time.Millisecond):
	}
}

func toyEvent(text string, keys ...delivery.ChannelKey) sim.Event {
	return deliverytest.Event{Text: text, To: keys}
}

func TestTheEventsOfAChannelAreOneBlockSharedByEveryConnectionThatListens(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	game.SetInterests(characterSix, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	a, b := connect(t, hub, playerOne), connect(t, hub, characterSix)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("hit", publicKey)})

	frameA, frameB := receiveAs[delivery.TickFrame](t, a), receiveAs[delivery.TickFrame](t, b)
	if len(frameA.Blocks) != 1 || len(frameB.Blocks) != 1 || frameA.Blocks[0] != frameB.Blocks[0] {
		t.Fatalf("the two connections were not given one block: %+v and %+v", frameA, frameB)
	}
	if got := string(frameA.Blocks[0].Events[0].Bytes); got != "hit" {
		t.Fatalf("the event is %q, want hit", got)
	}
	if game.EncodeCalls() != 1 {
		t.Fatalf("the event was encoded %d times, want 1", game.EncodeCalls())
	}
}

func TestAnEngineWithNoEventsStillGivesEveryListenerABeatAtEveryTick(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)

	for tick := uint64(1); tick <= 3; tick++ {
		hub.Emit(toyEngine, tick, nil)
	}

	for tick := uint64(1); tick <= 3; tick++ {
		frame := receiveAs[delivery.TickFrame](t, c)
		if frame.Tick != tick || frame.Generation != 1 || len(frame.Blocks) != 0 {
			t.Fatalf("the frame is %+v, want a beat at tick %d of the generation 1", frame, tick)
		}
	}
}

func TestAnEventOfAPrivateChannelIsGivenOnlyToTheConnectionThatListensToIt(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel), stateInterest(privateChannel))
	game.SetInterests(characterSix, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	owner, other := connect(t, hub, playerOne), connect(t, hub, characterSix)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("secret", privateKey), toyEvent("open", publicKey)})

	if got := receiveAs[delivery.TickFrame](t, owner); len(got.Blocks) != 2 {
		t.Fatalf("the owner was given %d blocks, want 2", len(got.Blocks))
	}
	frame := receiveAs[delivery.TickFrame](t, other)
	if len(frame.Blocks) != 1 || frame.Blocks[0].Channel != publicChannel {
		t.Fatalf("the other was given %+v, want only the public block", frame.Blocks)
	}
}

func TestAnEventThatNoConnectionListensToIsNotEncoded(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("nobody", privateKey)})
	receiveAs[delivery.TickFrame](t, c)

	if game.EncodeCalls() != 0 {
		t.Fatalf("%d events were encoded, want 0", game.EncodeCalls())
	}
}

func TestWhatAConnectionListensToChangesAtAnExactPlaceOfTheStream(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)

	hub.Emit(toyEngine, 1, []sim.Event{
		toyEvent("before", privateKey),
		deliverytest.Event{Listen: []deliverytest.Listening{{
			Claim: playerOne, Interests: []delivery.Interest{
				stateInterest(publicChannel), stateInterest(privateChannel),
			},
		}}},
	})
	hub.Emit(toyEngine, 2, []sim.Event{toyEvent("after", privateKey)})

	if frame := receiveAs[delivery.TickFrame](t, c); frame.Tick != 1 || len(frame.Blocks) != 0 ||
		frame.Generation != 1 {
		t.Fatalf("the tick of the change is %+v, want no block of the new channel", frame)
	}
	if sub := receiveAs[delivery.Subscribed](t, c); sub.Generation != 2 {
		t.Fatalf("the generation is %d, want 2", sub.Generation)
	}
	frame := receiveAs[delivery.TickFrame](t, c)
	if frame.Tick != 2 || frame.Generation != 2 || len(frame.Blocks) != 1 ||
		frame.Blocks[0].Channel != privateChannel {
		t.Fatalf("the next tick is %+v, want the new channel's block of the generation 2", frame)
	}
}

func TestAChannelThatIsNotPartOfTheStateMakesNoNewGeneration(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)

	hub.Emit(toyEngine, 1, []sim.Event{deliverytest.Event{Listen: []deliverytest.Listening{{
		Claim: playerOne, Interests: []delivery.Interest{
			stateInterest(publicChannel), {Channel: privateChannel},
		},
	}}}})
	hub.Emit(toyEngine, 2, []sim.Event{toyEvent("chat", privateKey)})

	receiveAs[delivery.TickFrame](t, c)
	frame := receiveAs[delivery.TickFrame](t, c)
	if frame.Generation != 1 || len(frame.Blocks) != 1 {
		t.Fatalf("the frame is %+v, want the same generation with the new block", frame)
	}
}

func TestAConnectionThatStopsListeningToAnEngineIsToldAndGetsNoMoreOfIt(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)

	hub.Emit(toyEngine, 1, []sim.Event{deliverytest.Event{Listen: []deliverytest.Listening{{
		Claim: playerOne,
	}}}})
	hub.Emit(toyEngine, 2, nil)

	receiveAs[delivery.TickFrame](t, c)
	if gone := receiveAs[delivery.Unsubscribed](t, c); gone.Engine != toyEngine {
		t.Fatalf("the engine is %v, want %v", gone.Engine, toyEngine)
	}
	receiveNothing(t, c)
}

func TestAConnectionThatDoesNotReadIsClosedAndTheOthersGoOn(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	game.SetInterests(characterSix, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), func(c *delivery.Config[string]) {
		c.QueueSize = 4
	})
	slow, fast := connect(t, hub, playerOne), connect(t, hub, characterSix)

	const ticks = 30
	for tick := uint64(1); tick <= ticks; tick++ {
		hub.Emit(toyEngine, tick, nil)
		if frame := receiveAs[delivery.TickFrame](t, fast); frame.Tick != tick {
			t.Fatalf("the reader was given the tick %d, want %d", frame.Tick, tick)
		}
	}
	select {
	case <-slow.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the connection that does not read was not closed")
	}
	if slow.Err() != delivery.ErrQueueFull {
		t.Fatalf("the reason is %v, want %v", slow.Err(), delivery.ErrQueueFull)
	}
	if _, held := hub.Holder(playerOne); held {
		t.Fatal("the claim of a closed connection is still held")
	}
}

func TestACloseFreesTheClaimsAtOnceAndTheConnectionStopsGettingFrames(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, playerOne)

	hub.Close(c)

	if _, held := hub.Holder(playerOne); held {
		t.Fatal("the claim is held after the close")
	}
	if c.Err() != delivery.ErrConnectionClosed {
		t.Fatalf("the reason is %v, want %v", c.Err(), delivery.ErrConnectionClosed)
	}
	replacement := hub.Open()
	if err := hub.Attach(replacement, []delivery.ClaimKey{playerOne}); err != nil {
		t.Fatalf("a freed claim was not given: %v", err)
	}
}

func TestFlushReturnsWhenWhatWasSentBeforeIsHandled(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetInterests(playerOne, stateInterest(publicChannel))
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := hub.Open()
	if err := hub.Attach(c, []delivery.ClaimKey{playerOne}); err != nil {
		t.Fatal(err)
	}
	for tick := uint64(1); tick <= 50; tick++ {
		hub.Emit(toyEngine, tick, nil)
	}

	hub.Flush()

	if hub.Backlog() != 0 || len(c.Out()) != 51 { // the engine is told, and a frame for each tick
		t.Fatalf("backlog %d, %d deliveries; want 0 and 51", hub.Backlog(), len(c.Out()))
	}
}
