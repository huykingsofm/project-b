package gateway_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/delivery/deliverytest"
	"github.com/huykingsofm/project-b/platform/sim"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest/toygateway"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
)

func pingFrame(clientTimeMs uint64) *transportv1.ClientFrame {
	return &transportv1.ClientFrame{Body: &transportv1.ClientFrame_Ping{
		Ping: &transportv1.Ping{ClientTimeMs: clientTimeMs},
	}}
}

func gameFrame(seq uint32, message []byte) *transportv1.ClientFrame {
	return &transportv1.ClientFrame{Body: &transportv1.ClientFrame_Game{
		Game: &transportv1.GameCommand{Seq: seq, Message: message},
	}}
}

func stateRequestFrame(engine, generation, minTick uint64) *transportv1.ClientFrame {
	return &transportv1.ClientFrame{Body: &transportv1.ClientFrame_StateRequest{
		StateRequest: &transportv1.StateRequest{
			EngineId: engine, Generation: generation, MinTick: minTick,
		},
	}}
}

func toyEvent(message string) sim.Event {
	return deliverytest.Event{
		Text: toygateway.EventText([]byte(message)),
		To:   []delivery.ChannelKey{toygateway.PublicChannelKey},
	}
}

// loginSubscribed logs a guest in, with the first player subscribing to the public channel of the
// toy engine, and returns the client after it was told that it subscribes.
func loginSubscribed(t *testing.T, gateway *toygateway.Gateway) *gatewaytest.Client {
	t.Helper()
	gateway.Game.SetSubscriptions(toygateway.PlayerClaim(1), toygateway.PublicChannel)
	c := gatewaytest.Dial(t, gateway.URL)
	c.SendTemporaryHello("An")
	if c.Receive().GetSubscribed() == nil {
		t.Fatal("the connection was not told that it subscribes")
	}
	return c
}

func TestATemporaryAccountIsWelcomedWithTheTickAndTheLimitsAndNoCharacter(t *testing.T) {
	g := toygateway.Start(t, nil)
	c := gatewaytest.Dial(t, g.URL)

	welcome := c.SendTemporaryHello("An")

	limits := welcome.GetLimits()
	if welcome.GetProtocolVersion() != gateway.ProtocolVersion ||
		welcome.GetCommandWindowMs() != 50 || welcome.GetHasCharacter() ||
		limits.GetMaxFrameBytes() != 16<<10 ||
		limits.GetMaxCommandsPerTick() != 8 || limits.GetMaxTextBytes() != 200 {
		t.Fatalf("the welcome is %v", welcome)
	}
}

func TestATokenComesBackAsTheSameGuestAndIsToldItsCharacter(t *testing.T) {
	g := toygateway.Start(t, nil)
	token := gatewaytest.NewGuestToken(t)
	first := gatewaytest.Dial(t, g.URL).SendGuestHello(token)
	player := g.World.Players()[0]
	if err := g.Accounts.LinkCharacter(player, 5); err != nil {
		t.Fatal(err)
	}

	back := gatewaytest.Dial(t, g.URL).SendGuestHello(token)

	if first.GetHasCharacter() || !back.GetHasCharacter() {
		t.Fatalf("the welcomes say %v then %v, want no character then one",
			first.GetHasCharacter(), back.GetHasCharacter())
	}
	if players := g.World.Players(); len(players) != 2 || players[0] != players[1] {
		t.Fatalf("the claims were asked for %v, want the same player twice", players)
	}
}

func TestATemporaryAccountIsRefusedWhenTheServerMakesNone(t *testing.T) {
	g := toygateway.StartWithAccounts(t, auth.New(authmemory.New(), auth.Options{}), nil)
	c := gatewaytest.Dial(t, g.URL)

	c.Send(gatewaytest.Hello(&transportv1.Hello_Temporary{
		Temporary: &transportv1.Temporary{Name: "An"},
	}))

	if code := c.ReceiveClose(); code != gateway.CloseCredentials {
		t.Fatalf("the connection was closed with %d, want %d", code, gateway.CloseCredentials)
	}
}

func TestATemporaryAccountIsForgottenWhenItsConnectionCloses(t *testing.T) {
	g := toygateway.Start(t, nil)
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")
	player := g.World.Players()[0]
	if err := g.Accounts.LinkCharacter(player, 5); err != nil {
		t.Fatal(err)
	}

	c.Close()

	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if _, linked, _ := g.Accounts.CharacterOf(player); !linked {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("the temporary account kept its character after its connection closed")
}

func TestAConnectionIsClosedWithTheCodeOfWhatIsWrongWithIt(t *testing.T) {
	cases := map[string]struct {
		send func(c *gatewaytest.Client)
		code uint16
	}{
		"a version that is not the one": {func(c *gatewaytest.Client) {
			hello := gatewaytest.Hello(nil)
			hello.GetHello().ProtocolVersion = 2
			c.Send(hello)
		}, gateway.CloseVersion},
		"a token that is not one": {func(c *gatewaytest.Client) {
			c.Send(gatewaytest.Hello(&transportv1.Hello_Guest{
				Guest: &transportv1.Guest{Token: "no one"},
			}))
		}, gateway.CloseCredentials},
		"a name that is empty": {func(c *gatewaytest.Client) {
			c.Send(gatewaytest.Hello(&transportv1.Hello_Temporary{
				Temporary: &transportv1.Temporary{},
			}))
		}, gateway.CloseCredentials},
		"no credentials": {func(c *gatewaytest.Client) {
			c.Send(gatewaytest.Hello(nil))
		}, gateway.CloseCredentials},
		"a frame before Hello": {func(c *gatewaytest.Client) {
			c.Send(pingFrame(1))
		}, gateway.CloseInvalidFrame},
		"bytes that are not a frame": {func(c *gatewaytest.Client) {
			c.SendBytes([]byte{0xff, 0xff, 0xff})
		}, gateway.CloseInvalidFrame},
		"Hello twice": {func(c *gatewaytest.Client) {
			c.SendTemporaryHello("An")
			temporary := &transportv1.Hello_Temporary{Temporary: &transportv1.Temporary{Name: "An"}}
			c.Send(gatewaytest.Hello(temporary))
		}, gateway.CloseInvalidFrame},
	}
	for what, test := range cases {
		g := toygateway.Start(t, nil)
		c := gatewaytest.Dial(t, g.URL)

		test.send(c)

		if code := c.ReceiveClose(); code != test.code {
			t.Fatalf("%s: the connection was closed with %d, want %d", what, code, test.code)
		}
	}
}

func TestAConnectionThatSaysNothingIsClosedWhenTheTimeForHelloIsUp(t *testing.T) {
	g := toygateway.Start(t, func(c *gateway.Config) { c.HelloTimeout = 100 * time.Millisecond })

	if code := gatewaytest.Dial(t, g.URL).ReceiveClose(); code != gateway.CloseInvalidFrame {
		t.Fatalf("the connection was closed with %d, want %d", code, gateway.CloseInvalidFrame)
	}
}

func TestAFrameLargerThanTheLimitClosesTheConnection(t *testing.T) {
	g := toygateway.Start(t, func(c *gateway.Config) { c.MaxFrameBytes = 100 })
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")

	c.Send(gameFrame(1, bytes.Repeat([]byte("x"), 150)))

	if code := c.ReceiveClose(); code != gateway.CloseInvalidFrame {
		t.Fatalf("the connection was closed with %d, want %d", code, gateway.CloseInvalidFrame)
	}
}

func TestAPingIsAnsweredWithTheTimeOfTheClient(t *testing.T) {
	g := toygateway.Start(t, nil)
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")

	c.Send(pingFrame(1234))

	pong := c.Receive().GetPong()
	if pong.GetClientTimeMs() != 1234 || pong.GetServerTimeMs() == 0 {
		t.Fatalf("the pong is %v", pong)
	}
}

func TestTheEventsOfAChannelThatTheConnectionSubscribesToComeAsAFrameOfTheTick(t *testing.T) {
	g := toygateway.Start(t, nil)
	c := loginSubscribed(t, g)

	g.Hub.Emit(toygateway.ToyEngine, 1, []sim.Event{toyEvent("hit")})

	batch := c.Receive().GetBatch()
	events := batch.GetEvents()
	if batch.GetEngineId() != uint64(toygateway.ToyEngine) || batch.GetTick() != 1 ||
		batch.GetGeneration() != 1 || len(events) != 1 || string(events[0].GetMessage()) != "hit" {
		t.Fatalf("the frame is %v", batch)
	}
}

func TestAStateIsGivenForTheGenerationThatTheConnectionWasToldAndTheClockOfTheSyncStops(
	t *testing.T,
) {
	g := toygateway.Start(t, func(c *gateway.Config) { c.SyncTimeout = 300 * time.Millisecond })
	deliverytest.PublishToy(g.Store, toygateway.ToyEngine, 5, 42)
	g.Game.SetSubscriptions(toygateway.PlayerClaim(1), toygateway.PublicChannel)
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")
	subscribed := c.Receive().GetSubscribed()

	c.Send(stateRequestFrame(subscribed.GetEngineId(), subscribed.GetGeneration(), 0))

	state := c.Receive().GetState()
	if string(state.GetView()) != "42" || state.GetTick() != 5 {
		t.Fatalf("the state is %v, want 42 at the tick 5", state)
	}
	time.Sleep(600 * time.Millisecond) // twice the time for the sync: the clock has stopped
	c.Send(pingFrame(1))
	if c.Receive().GetPong() == nil {
		t.Fatal("the connection was closed after the sync")
	}
}

func TestAConnectionThatDoesNotAskForTheStateInTimeIsClosed(t *testing.T) {
	g := toygateway.Start(t, func(c *gateway.Config) { c.SyncTimeout = 100 * time.Millisecond })
	c := loginSubscribed(t, g)

	if code := c.ReceiveClose(); code != gateway.CloseSyncTimeout {
		t.Fatalf("the connection was closed with %d, want %d", code, gateway.CloseSyncTimeout)
	}
}

func TestACommandGoesToTheWorldWithTheClaimsOfTheConnectionAndARefusalComesBackWithItsSeq(
	t *testing.T,
) {
	g := toygateway.Start(t, nil)
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")
	c.Send(gameFrame(7, []byte("move")))
	c.Send(pingFrame(1)) // the pong comes after the command was given
	c.Receive()

	commands := g.World.Commands()
	claims := g.World.ClaimsOfCommands()
	if len(commands) != 1 || string(commands[0]) != "move" ||
		len(claims[0]) != 1 || claims[0][0] != toygateway.PlayerClaim(1) {
		t.Fatalf("the world was given %q with %v", commands, claims)
	}
	c.ReceiveNothing()

	g.World.Refuse(gateway.RefusalGameFrom + 3)
	c.Send(gameFrame(8, []byte("attack")))
	refusal := c.Receive().GetRefusal()
	if refusal.GetClientSeq() != 8 || refusal.GetCode() != uint32(gateway.RefusalGameFrom+3) {
		t.Fatalf("the refusal is %v, want the seq 8 and the code of the game", refusal)
	}
}

func TestACommandOverTheLimitOfATickIsRefusedAndTheConnectionStaysOpen(t *testing.T) {
	g := toygateway.Start(t, func(c *gateway.Config) {
		c.MaxCommandsPerTick = 2
		c.CommandWindow = 10 * time.Second // the whole test is one window
	})
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")

	for seq := uint32(1); seq <= 5; seq++ {
		c.Send(gameFrame(seq, []byte("move")))
	}

	for seq := uint32(3); seq <= 5; seq++ {
		refusal := c.Receive().GetRefusal()
		if refusal.GetClientSeq() != seq || refusal.GetCode() != uint32(gateway.RefusalTooFast) {
			t.Fatalf("the refusal is %v, want the seq %d and too fast", refusal, seq)
		}
	}
	if got := len(g.World.Commands()); got != 2 {
		t.Fatalf("the world was given %d commands, want 2", got)
	}
}

func TestAConnectionOverTheLimitInManyTicksInARowIsClosed(t *testing.T) {
	g := toygateway.Start(t, func(c *gateway.Config) {
		c.MaxCommandsPerTick = 1
		c.CommandWindow = 20 * time.Millisecond
	})
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")
	stop := time.After(4 * time.Second)

	for {
		select {
		case <-stop:
			t.Fatal("the connection was not closed")
		default:
		}
		c.Send(gameFrame(1, []byte("move")))
		if code, closed := c.ReceiveCloseWithin(5 * time.Millisecond); closed {
			if code != gateway.CloseTooManyCommands {
				t.Fatalf("closed with %d, want %d", code, gateway.CloseTooManyCommands)
			}
			return
		}
	}
}

func TestANewerConnectionTakesTheClaimsAndTheOlderOneIsClosedWithNoRelease(t *testing.T) {
	g := toygateway.Start(t, nil)
	older := gatewaytest.Dial(t, g.URL)
	token := gatewaytest.NewGuestToken(t)
	older.SendGuestHello(token)

	newer := gatewaytest.Dial(t, g.URL)
	newer.SendGuestHello(token)

	if code := older.ReceiveClose(); code != gateway.CloseReplaced {
		t.Fatalf("the older connection was closed with %d, want %d", code, gateway.CloseReplaced)
	}
	g.Hub.WaitUntilCaughtUp()
	if released := g.Game.ReleasedClaims(); len(released) != 0 {
		t.Fatalf("the game was told %v, want nothing: the claims were never free", released)
	}
	newer.Send(pingFrame(1))
	if newer.Receive().GetPong() == nil {
		t.Fatal("the newer connection was closed")
	}
}

func TestAConnectionThatSaysNothingIsClosedAndOneThatPingsStaysOpen(t *testing.T) {
	g := toygateway.Start(t, func(c *gateway.Config) {
		c.HeartbeatPeriod = 100 * time.Millisecond
	})
	silent, alive := gatewaytest.Dial(t, g.URL), gatewaytest.Dial(t, g.URL)
	silent.SendTemporaryHello("An")
	alive.SendTemporaryHello("Binh")

	for range 10 {
		time.Sleep(50 * time.Millisecond)
		alive.Send(pingFrame(1))
	}

	if code := silent.ReceiveClose(); code != gateway.CloseSilent {
		t.Fatalf("the silent connection was closed with %d, want %d", code, gateway.CloseSilent)
	}
	if alive.Receive().GetPong() == nil {
		t.Fatal("the connection that pings was closed")
	}
}

func TestEveryConnectionIsClosedWhenTheGatewayStops(t *testing.T) {
	g := toygateway.Start(t, nil)
	c := gatewaytest.Dial(t, g.URL)
	c.SendTemporaryHello("An")

	g.Stop()

	if code := c.ReceiveClose(); code != gateway.CloseStopping {
		t.Fatalf("the connection was closed with %d, want %d", code, gateway.CloseStopping)
	}
}

func TestAConnectionThatDoesNotReadIsClosedAndItsClaimsAreReleasedWhileTheOthersGoOn(t *testing.T) {
	g := toygateway.Start(t, func(c *gateway.Config) {
		c.MaxPendingFrames = 4
		c.CloseGrace = 100 * time.Millisecond
	})
	g.Game.SetSubscriptions(toygateway.PlayerClaim(1), toygateway.PublicChannel)
	g.Game.SetSubscriptions(toygateway.PlayerClaim(2), toygateway.PublicChannel)
	slow, reader := gatewaytest.Dial(t, g.URL), gatewaytest.Dial(t, g.URL)
	slow.SendTemporaryHello("An")
	slow.Receive()
	reader.SendTemporaryHello("Binh")
	reader.Receive()
	slow.Pause()

	// one tick at a time, each read by the reader before the next: the socket of the one that does
	// not read fills, and its frames wait to be written
	large := string(bytes.Repeat([]byte("x"), 256<<10))
	for tick := uint64(1); tick <= 100; tick++ {
		g.Hub.Emit(toygateway.ToyEngine, tick, []sim.Event{toyEvent(large)})
		if got := reader.Receive().GetBatch().GetTick(); got != tick {
			t.Fatalf("the reader was given the tick %d, want %d", got, tick)
		}
	}
	slow.Resume()
	if code := slow.ReceiveClose(); code != gateway.CloseQueueFull && code != 1006 {
		t.Fatalf("the connection that does not read was closed with %d", code)
	}
	g.Hub.WaitUntilCaughtUp()
	released := g.Game.ReleasedClaims()
	if len(released) != 1 || released[0][0] != toygateway.PlayerClaim(1) {
		t.Fatalf("the game was told %v, want the claim of the first player alone", released)
	}
}
