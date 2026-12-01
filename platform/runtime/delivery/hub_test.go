package delivery_test

import (
	"errors"
	"strings"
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

// connect opens a connection, gives it the claim, and waits for the engine to be told to it.
func connect(
	t *testing.T, hub *delivery.Hub[string], claim delivery.ClaimKey,
) *delivery.Connection {
	t.Helper()
	c := hub.Open()
	if err := hub.Takeover(c, []delivery.ClaimKey{claim}); err != nil {
		t.Fatal(err)
	}
	receiveAs[delivery.SubscribedFrame](t, c)
	return c
}

func receive(t *testing.T, c *delivery.Connection) delivery.Frame {
	t.Helper()
	select {
	case d := <-c.Out():
		return d
	case <-time.After(5 * time.Second):
		t.Fatal("nothing was given to the connection")
		return nil
	}
}

func receiveAs[D delivery.Frame](t *testing.T, c *delivery.Connection) D {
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

func TestTheEventsOfAChannelAreOneBlockSharedByEveryConnectionThatSubscribes(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	game.SetSubscriptions(claimB, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	a, b := connect(t, hub, claimA), connect(t, hub, claimB)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("hit", publicKey)})

	frameA, frameB := receiveAs[delivery.TickFrame](t, a), receiveAs[delivery.TickFrame](t, b)
	if len(frameA.Blocks) != 1 || len(frameB.Blocks) != 1 || frameA.Blocks[0] != frameB.Blocks[0] {
		t.Fatalf("the two connections were not given one block: %+v and %+v", frameA, frameB)
	}
	if got := string(frameA.Blocks[0].Bytes); got != "hit" || frameA.Blocks[0].Count != 1 {
		t.Fatalf("the event is %q, want hit", got)
	}
	if game.EncodeCalls() != 1 {
		t.Fatalf("the event was encoded %d times, want 1", game.EncodeCalls())
	}
}

func TestAnEventThatTheEncoderGivesNoBytesForIsLeftOutOfTheBlock(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	a := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("", publicKey), toyEvent("hit", publicKey)})

	block := receiveAs[delivery.TickFrame](t, a).Blocks[0]
	if string(block.Bytes) != "hit" || block.Count != 1 {
		t.Fatalf("the block is %q of %d events, want hit of 1", block.Bytes, block.Count)
	}
}

func TestATickWhoseOnlyEventsHaveNoBytesIsABeatWithNoBlock(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	a := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("", publicKey)})

	if frame := receiveAs[delivery.TickFrame](t, a); frame.Tick != 1 || len(frame.Blocks) != 0 {
		t.Fatalf("the frame is %+v, want a beat at tick 1 with no block", frame)
	}
}

func TestAnEngineWithNoEventsStillGivesEverySubscriberABeatAtEveryTick(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)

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

func TestAnEventOfAPrivateChannelIsGivenOnlyToTheConnectionThatSubscribesToIt(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel, privateChannel)
	game.SetSubscriptions(claimB, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	owner, other := connect(t, hub, claimA), connect(t, hub, claimB)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("secret", privateKey), toyEvent("open", publicKey)})

	if got := receiveAs[delivery.TickFrame](t, owner); len(got.Blocks) != 2 {
		t.Fatalf("the owner was given %d blocks, want 2", len(got.Blocks))
	}
	frame := receiveAs[delivery.TickFrame](t, other)
	if len(frame.Blocks) != 1 || frame.Blocks[0].Channel != publicChannel {
		t.Fatalf("the other was given %+v, want only the public block", frame.Blocks)
	}
}

func TestAnEventThatNoConnectionSubscribesToIsNotEncoded(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("nobody", privateKey)})
	receiveAs[delivery.TickFrame](t, c)

	if game.EncodeCalls() != 0 {
		t.Fatalf("%d events were encoded, want 0", game.EncodeCalls())
	}
}

func TestWhatAConnectionSubscribesToChangesAtAnExactPlaceOfTheStream(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{
		toyEvent("before", privateKey),
		deliverytest.Event{Subscribe: []deliverytest.Subscribing{{
			Claim: claimA, Channels: []delivery.Channel{
				publicChannel, privateChannel,
			},
		}}},
	})
	hub.Emit(toyEngine, 2, []sim.Event{toyEvent("after", privateKey)})

	if frame := receiveAs[delivery.TickFrame](t, c); frame.Tick != 1 || len(frame.Blocks) != 0 ||
		frame.Generation != 1 {
		t.Fatalf("the tick of the change is %+v, want no block of the new channel", frame)
	}
	if sub := receiveAs[delivery.SubscribedFrame](t, c); sub.Generation != 2 {
		t.Fatalf("the generation is %d, want 2", sub.Generation)
	}
	frame := receiveAs[delivery.TickFrame](t, c)
	if frame.Tick != 2 || frame.Generation != 2 || len(frame.Blocks) != 1 ||
		frame.Blocks[0].Channel != privateChannel {
		t.Fatalf("the next tick is %+v, want the new channel's block of the generation 2", frame)
	}
}

func TestAChannelThatStopsMakesANewGenerationLikeOneThatStarts(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel, privateChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{deliverytest.Event{Subscribe: []deliverytest.Subscribing{{
		Claim: claimA, Channels: []delivery.Channel{publicChannel},
	}}}})

	receiveAs[delivery.TickFrame](t, c)
	if sub := receiveAs[delivery.SubscribedFrame](t, c); sub.Generation != 2 {
		t.Fatalf("the generation is %d, want 2", sub.Generation)
	}
}

func TestAConnectionThatStopsSubscribingToAnEngineIsToldAndGetsNoMoreOfIt(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{deliverytest.Event{Subscribe: []deliverytest.Subscribing{{
		Claim: claimA,
	}}}})
	hub.Emit(toyEngine, 2, nil)

	receiveAs[delivery.TickFrame](t, c)
	if gone := receiveAs[delivery.UnsubscribedFrame](t, c); gone.Engine != toyEngine {
		t.Fatalf("the engine is %v, want %v", gone.Engine, toyEngine)
	}
	receiveNothing(t, c)
}

func TestAConnectionThatDoesNotReadIsClosedAndTheOthersGoOn(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	game.SetSubscriptions(claimB, publicChannel)
	hub := deliverytest.RunHub(
		t, game, stable.NewStateStore(), func(c *delivery.HubConfig[string]) { c.QueueSize = 4 },
	)
	slow, fast := connect(t, hub, claimA), connect(t, hub, claimB)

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
	if _, held := hub.Holder(claimA); held {
		t.Fatal("the claim of a closed connection is still held")
	}
}

func TestACloseFreesTheClaimsAtOnceAndTheConnectionStopsGettingFrames(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)

	hub.Close(c)

	if _, held := hub.Holder(claimA); held {
		t.Fatal("the claim is held after the close")
	}
	if c.Err() != delivery.ErrConnectionClosed {
		t.Fatalf("the reason is %v, want %v", c.Err(), delivery.ErrConnectionClosed)
	}
	replacement := hub.Open()
	if err := hub.Takeover(replacement, []delivery.ClaimKey{claimA}); err != nil {
		t.Fatalf("a freed claim was not given: %v", err)
	}
}

// holdBoth opens a connection and gives it the claims A and B.
func holdBoth(t *testing.T, hub *delivery.Hub[string]) *delivery.Connection {
	t.Helper()
	c := hub.Open()
	if err := hub.Takeover(c, []delivery.ClaimKey{claimA, claimB}); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAConnectionThatTakesTheClaimsOfAnotherClosesItAndTheGameIsToldNothingOfThem(
	t *testing.T,
) {
	game := deliverytest.NewGame()
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	older := holdBoth(t, hub)
	newer := hub.Open()

	if err := hub.Takeover(newer, []delivery.ClaimKey{claimA, claimB}); err != nil {
		t.Fatalf("the claims of an older connection were not taken: %v", err)
	}
	hub.WaitUntilCaughtUp()

	if older.Err() != delivery.ErrReplaced {
		t.Fatalf("the reason is %v, want %v", older.Err(), delivery.ErrReplaced)
	}
	if holder, _ := hub.Holder(claimA); holder != newer.ID() {
		t.Fatalf("the holder of the claim A is %d, want %d", holder, newer.ID())
	}
	if got := game.ReleasedClaims(); len(got) != 0 {
		t.Fatalf("the game was told %v, want nothing: the claims were never free", got)
	}
}

func TestTheGameIsToldOfTheClaimsThatAReplacedConnectionStillHolds(t *testing.T) {
	game := deliverytest.NewGame()
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	older := holdBoth(t, hub)
	newer := hub.Open()

	if err := hub.Takeover(newer, []delivery.ClaimKey{claimA}); err != nil {
		t.Fatal(err)
	}
	hub.WaitUntilCaughtUp()

	if older.Err() != delivery.ErrReplaced {
		t.Fatalf("the reason is %v, want %v", older.Err(), delivery.ErrReplaced)
	}
	if got := game.ReleasedClaims(); len(got) != 1 || len(got[0]) != 1 || got[0][0] != claimB {
		t.Fatalf("the game was told %v, want the claim B alone", got)
	}
	hub.Close(older) // the close of a connection that was replaced tells nothing more
	hub.WaitUntilCaughtUp()
	if got := game.ReleasedClaims(); len(got) != 1 {
		t.Fatalf("the game was told %v, want it told once", got)
	}
}

func TestATakeoverThatWouldGiveTwoClaimsOfAKindChangesNothing(t *testing.T) {
	game := deliverytest.NewGame()
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	older := holdBoth(t, hub)
	newer := hub.Open()
	if err := hub.Takeover(newer, []delivery.ClaimKey{claimC}); err != nil {
		t.Fatal(err)
	}

	err := hub.Takeover(newer, []delivery.ClaimKey{claimA, claimB})

	if !errors.Is(err, delivery.ErrClaimKindHeld) {
		t.Fatalf("the takeover gave %v, want ErrClaimKindHeld", err)
	}
	hub.WaitUntilCaughtUp()
	if older.Err() != nil {
		t.Fatalf("the older connection was closed with %v", older.Err())
	}
	if holder, _ := hub.Holder(claimA); holder != older.ID() {
		t.Fatalf("the holder of the claim A is %d, want %d", holder, older.ID())
	}
}

func TestFlushReturnsWhenWhatWasSentBeforeIsHandled(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := hub.Open()
	if err := hub.Takeover(c, []delivery.ClaimKey{claimA}); err != nil {
		t.Fatal(err)
	}
	for tick := uint64(1); tick <= 50; tick++ {
		hub.Emit(toyEngine, tick, nil)
	}

	hub.WaitUntilCaughtUp()

	if hub.Backlog() != 0 || len(c.Out()) != 51 { // the engine is told, and a frame for each tick
		t.Fatalf("backlog %d, %d frames; want 0 and 51", hub.Backlog(), len(c.Out()))
	}
}

func TestAnEngineThatRetiresIsLetGoOfByEveryConnectionThatSubscribedToIt(t *testing.T) {
	const otherEngine sim.StateID = 2
	otherChannel := delivery.Channel{Engine: otherEngine, Key: publicKey}
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel, otherChannel)
	game.SetSubscriptions(claimB, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	both, onlyOne := connect(t, hub, claimA), connect(t, hub, claimB)
	receiveAs[delivery.SubscribedFrame](t, both) // the second engine

	hub.EngineRetired(toyEngine)

	for name, c := range map[string]*delivery.Connection{"both": both, "only one": onlyOne} {
		if gone := receiveAs[delivery.UnsubscribedFrame](t, c); gone.Engine != toyEngine {
			t.Fatalf("the connection %s was told %v, want %v", name, gone.Engine, toyEngine)
		}
	}
	hub.Emit(toyEngine, 1, nil)
	hub.Emit(otherEngine, 1, nil)
	if frame := receiveAs[delivery.TickFrame](t, both); frame.Engine != otherEngine {
		t.Fatalf("the connection that subscribes to both was given %v after the retire, want %v",
			frame.Engine, otherEngine)
	}
	receiveNothing(t, onlyOne)
}

func TestWhenTheHubStopsItHandlesWhatWasSentClosesEveryConnectionAndFreesItsClaims(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub, stop := deliverytest.StartHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)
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
	if _, held := hub.Holder(claimA); held {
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
	if err := hub.Takeover(early, []delivery.ClaimKey{claimA}); err != delivery.ErrHubStopped {
		t.Fatalf("a claim given after the stop gave %v, want %v", err, delivery.ErrHubStopped)
	}
	if _, held := hub.Holder(claimA); held {
		t.Fatal("a claim was kept by a hub that stopped")
	}
	hub.Emit(toyEngine, 1, nil) // nothing waits for it, and it does not wait
	hub.RequestState(early, toyEngine, 1, 0)
}

func TestAStateAskedForByAConnectionThatWasClosedIsNeverGiven(t *testing.T) {
	store := stable.NewStateStore()
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, store, nil)
	deliverytest.PublishToy(store, toyEngine, 3, 30)
	c := connect(t, hub, claimA)
	hub.Emit(toyEngine, 3, nil)
	receiveAs[delivery.TickFrame](t, c)
	hub.Close(c)

	hub.RequestState(c, toyEngine, 1, 0)

	receiveNothing(t, c)
}

func TestTheEntriesOfABlockAreJoinedInOrderAndAnEventForAChannelTwiceIsAddedOnce(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	c := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{
		toyEvent("one", publicKey, publicKey), toyEvent("two", publicKey),
	})

	frame := receiveAs[delivery.TickFrame](t, c)
	if len(frame.Blocks) != 1 {
		t.Fatalf("the frame holds %d blocks, want 1", len(frame.Blocks))
	}
	if block := frame.Blocks[0]; string(block.Bytes) != "onetwo" || block.Count != 2 {
		t.Fatalf("the block is %q with %d events, want onetwo with 2", block.Bytes, block.Count)
	}
}

func TestTheGameIsToldTheClaimsOfAConnectionThatIsClosedAndOfOneWhoseQueueIsFull(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	game.SetSubscriptions(claimB, publicChannel)
	hub := deliverytest.RunHub(
		t, game, stable.NewStateStore(), func(c *delivery.HubConfig[string]) { c.QueueSize = 2 },
	)
	closed, slow := connect(t, hub, claimA), connect(t, hub, claimB)
	hub.Close(closed)
	hub.Close(closed) // a second close frees nothing, and tells nothing
	hub.WaitUntilCaughtUp()
	if got := game.ReleasedClaims(); len(got) != 1 || len(got[0]) != 1 || got[0][0] != claimA {
		t.Fatalf("the game was told %v, want the claim A alone", got)
	}

	for tick := uint64(1); tick <= 10; tick++ {
		hub.Emit(toyEngine, tick, nil)
	}
	hub.WaitUntilCaughtUp()
	<-slow.Done()
	hub.WaitUntilCaughtUp()
	if got := game.ReleasedClaims(); len(got) != 2 || got[1][0] != claimB {
		t.Fatalf("the game was told %v, want the claim B after the claim A", got)
	}
}

func TestTheGameIsNotToldWhenTheHubStopsNorOfAConnectionThatHeldNoClaim(t *testing.T) {
	game := deliverytest.NewGame()
	game.SetSubscriptions(claimA, publicChannel)
	hub, stop := deliverytest.StartHub(t, game, stable.NewStateStore(), nil)
	connect(t, hub, claimA)
	hub.Close(hub.Open())
	hub.WaitUntilCaughtUp()

	stop()

	if got := game.ReleasedClaims(); len(got) != 0 {
		t.Fatalf("the game was told %v, want nothing", got)
	}
}

func TestAnEventForTwoChannelsThatAConnectionSubscribesToIsInItsFrameOnce(t *testing.T) {
	game := deliverytest.NewGame()
	other := delivery.ChannelKey{Kind: 9, ID: 1}
	game.SetSubscriptions(claimA, publicChannel, delivery.Channel{Engine: toyEngine, Key: other})
	game.SetSubscriptions(claimB, publicChannel)
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	a, b := connect(t, hub, claimA), connect(t, hub, claimB)

	// the first event is for both channels, the second for the second only, the third for the first
	hub.Emit(toyEngine, 1, []sim.Event{
		toyEvent("one", publicKey, other), toyEvent("two", other), toyEvent("three", publicKey),
	})

	frameA, frameB := receiveAs[delivery.TickFrame](t, a), receiveAs[delivery.TickFrame](t, b)
	var held []string
	for _, block := range frameA.Blocks {
		held = append(held, string(block.Bytes))
	}
	if got := strings.Join(held, "|"); got != "onethree|two" {
		t.Fatalf("the connection of two channels was given %q, want onethree and two", got)
	}
	// the connection of one channel is given the block that is shared, as it was
	if len(frameB.Blocks) != 1 || frameB.Blocks[0] != frameA.Blocks[0] ||
		string(frameB.Blocks[0].Bytes) != "onethree" {
		t.Fatalf("the other connection was given %+v, want the first block as it is", frameB.Blocks)
	}
}

func TestABlockThatHoldsOnlyEventsOfAnEarlierOneIsLeftOutOfTheFrame(t *testing.T) {
	game := deliverytest.NewGame()
	other := delivery.ChannelKey{Kind: 9, ID: 1}
	game.SetSubscriptions(claimA, publicChannel, delivery.Channel{Engine: toyEngine, Key: other})
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	a := connect(t, hub, claimA)

	hub.Emit(toyEngine, 1, []sim.Event{toyEvent("one", publicKey, other)})

	frame := receiveAs[delivery.TickFrame](t, a)
	only := len(frame.Blocks) == 1 && string(frame.Blocks[0].Bytes) == "one" &&
		frame.Blocks[0].Count == 1
	if !only {
		t.Fatalf("the frame is %+v, want one block with the event once", frame.Blocks)
	}
}

func TestTheRepeatsOfOneTickAreForgottenAtTheNext(t *testing.T) {
	game := deliverytest.NewGame()
	other := delivery.ChannelKey{Kind: 9, ID: 1}
	game.SetSubscriptions(claimA, publicChannel, delivery.Channel{Engine: toyEngine, Key: other})
	hub := deliverytest.RunHub(t, game, stable.NewStateStore(), nil)
	a := connect(t, hub, claimA)

	for tick := uint64(1); tick <= 3; tick++ {
		hub.Emit(toyEngine, tick, []sim.Event{toyEvent("e", publicKey, other)})
		frame := receiveAs[delivery.TickFrame](t, a)
		if len(frame.Blocks) != 1 || frame.Blocks[0].Count != 1 {
			t.Fatalf("tick %d: the frame is %+v, want the event once", tick, frame.Blocks)
		}
	}
}
