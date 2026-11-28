package deliverygame_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/deliverygametest"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// theWorld is the test world of the game with its events going to a hub that runs, and the
// directory and the game that the hub is given.
type theWorld struct {
	cluster   *testkit.Cluster
	hub       *delivery.Hub[state.Tags]
	directory *deliverygame.Directory
	game      *deliverygame.Game
	store     *stable.StateStore
}

func aWorldWhoseEventsGoToAHub(t *testing.T) theWorld {
	t.Helper()
	store := stable.NewStateStore()
	directory := deliverygame.NewDirectory()
	game := deliverygame.NewGame(testkit.World, directory, deliverygametest.TextEncoder{})
	hub, err := delivery.NewHub(delivery.Config[state.Tags]{
		Tags: game, Interests: game, Routes: game, Events: game, Views: game, Copies: store,
		StateEvery: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		hub.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	o := testkit.Options(t, 7)
	o.Emitter, o.StableStore = hub, store
	return theWorld{
		cluster: testkit.NewCluster(t, o, 0), hub: hub, directory: directory, game: game,
		store: store,
	}
}

// listenedTo reads what the connection is given until nothing comes for a while, and returns the
// engines it listens to at the end, each with the generation, and the states it was given.
func listenedTo(
	t *testing.T, c *delivery.Connection,
) (map[sim.StateID]uint64, map[sim.StateID]string) {
	t.Helper()
	listening, states := map[sim.StateID]uint64{}, map[sim.StateID]string{}
	for {
		select {
		case d := <-c.Out():
			switch d := d.(type) {
			case delivery.Subscribed:
				listening[d.Engine] = d.Generation
			case delivery.Unsubscribed:
				delete(listening, d.Engine)
			case delivery.StateReady:
				states[d.Engine] = string(d.View)
			case delivery.StateRefused:
				t.Fatalf("a state was refused: %+v", d)
			}
		case <-time.After(150 * time.Millisecond):
			return listening, states
		}
	}
}

func enginesOf(listening map[sim.StateID]uint64) []sim.StateID {
	engines := make([]sim.StateID, 0, len(listening))
	for engine := range listening {
		engines = append(engines, engine)
	}
	slices.Sort(engines)
	return engines
}

func TestTheDirectoryThatTheEventsKeepIsTheOneThatIsReadFromTheCopies(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	testkit.Enter(t, w.cluster, testkit.Zone1, 1, "An")
	testkit.Enter(t, w.cluster, testkit.Zone1, 2, "Binh")
	testkit.Enter(t, w.cluster, testkit.Zone2, 3, "Cuong")
	w.hub.Flush()

	read := deliverygame.NewDirectory()
	read.Load(w.store, []sim.StateID{testkit.Layer1, testkit.Layer2, testkit.Layer3})

	for _, id := range []state.CharacterID{1, 2, 3} {
		kept, loaded := w.directory.TagsOf(id).All(), read.TagsOf(id).All()
		if len(kept) != 2 || !slices.Equal(kept, loaded) {
			t.Fatalf("the character %d is %v by the events and %v by the copies", id, kept, loaded)
		}
	}
	if layer, _ := w.directory.TagsOf(3).Get(state.ZoneLayerTag); layer != uint64(testkit.Layer3) {
		t.Fatalf("the character 3 is in the zonelayer %d, want %d", layer, testkit.Layer3)
	}
}

func TestAConnectionThatHoldsACharacterListensToItsWorldZoneAndZonelayerAndIsTold(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	testkit.Enter(t, w.cluster, testkit.Zone1, 1, "An")
	testkit.Enter(t, w.cluster, testkit.Zone1, 2, "Binh")
	w.hub.Flush()

	c := w.hub.Open()
	claims := []delivery.ClaimKey{deliverygame.PlayerClaim(31), deliverygame.CharacterClaim(1)}
	if err := w.hub.Attach(c, claims); err != nil {
		t.Fatal(err)
	}
	listening, _ := listenedTo(t, c)
	want := []sim.StateID{testkit.World, testkit.Zone1, testkit.Layer1}
	if got := enginesOf(listening); !slices.Equal(got, want) {
		t.Fatalf("the connection listens to %v, want %v", got, want)
	}
	for engine, generation := range listening {
		w.hub.RequestState(c, engine, generation, 0)
	}
	_, states := listenedTo(t, c)

	wantStates := map[sim.StateID]string{
		testkit.World:  "world items=0",
		testkit.Zone1:  "zone map=10x5 exits=1",
		testkit.Layer1: fmt.Sprintf("zonelayer zone=%d self=1 entities=2", testkit.Zone1),
	}
	for engine, text := range wantStates {
		if states[engine] != text {
			t.Fatalf("the state of %v is %q, want %q", engine, states[engine], text)
		}
	}
}

func TestACharacterThatTakesAnExitMovesItsConnectionToTheZoneAndZonelayerItArrivesIn(
	t *testing.T,
) {
	w := aWorldWhoseEventsGoToAHub(t)
	testkit.WalkToTheEastExit(t, w.cluster, 1)
	w.hub.Flush()
	c := w.hub.Open()
	claims := []delivery.ClaimKey{deliverygame.PlayerClaim(31), deliverygame.CharacterClaim(1)}
	if err := w.hub.Attach(c, claims); err != nil {
		t.Fatal(err)
	}
	if listening, _ := listenedTo(t, c); !slices.Equal(
		enginesOf(listening), []sim.StateID{testkit.World, testkit.Zone1, testkit.Layer1},
	) {
		t.Fatalf("before the exit the connection listens to %v", enginesOf(listening))
	}

	w.cluster.ZoneLayer(testkit.Layer1).SendCommand(command.ZoneLayerCharacterExitToCommand{
		CharacterID: 1, ExitEntityID: testkit.EastExit,
	})
	testkit.Steps(t, w.cluster, 10)
	w.hub.Flush()

	// the engines it listened to before are told, so the whole of what it listens to is read again
	listening := map[sim.StateID]uint64{
		testkit.World: 1, testkit.Zone1: 1, testkit.Layer1: 1,
	}
	for {
		select {
		case d := <-c.Out():
			switch d := d.(type) {
			case delivery.Subscribed:
				listening[d.Engine] = d.Generation
			case delivery.Unsubscribed:
				delete(listening, d.Engine)
			}
			continue
		case <-time.After(150 * time.Millisecond):
		}
		break
	}
	want := []sim.StateID{testkit.World, testkit.Zone2, testkit.Layer3}
	if got := enginesOf(listening); !slices.Equal(got, want) {
		t.Fatalf("after the exit the connection listens to %v, want %v", got, want)
	}
}

func TestAZonelayerThatRetiresIsLetGoOfByTheConnectionAndTheDirectory(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	testkit.Enter(t, w.cluster, testkit.Zone1, 1, "An")
	w.hub.Flush()
	c := w.hub.Open()
	claims := []delivery.ClaimKey{deliverygame.PlayerClaim(31), deliverygame.CharacterClaim(1)}
	if err := w.hub.Attach(c, claims); err != nil {
		t.Fatal(err)
	}
	listenedTo(t, c)

	w.hub.EngineRetired(testkit.Layer1)
	w.hub.Flush()

	listening := map[sim.StateID]uint64{testkit.World: 1, testkit.Zone1: 1, testkit.Layer1: 1}
	for len(c.Out()) > 0 {
		if gone, ok := (<-c.Out()).(delivery.Unsubscribed); ok {
			delete(listening, gone.Engine)
		}
	}
	// the character is in no place now, so the connection keeps its world only
	if got, want := enginesOf(listening), []sim.StateID{testkit.World}; !slices.Equal(got, want) {
		t.Fatalf("the connection listens to %v after its zonelayer retired, want %v", got, want)
	}
	if got := w.directory.TagsOf(1).All(); len(got) != 0 {
		t.Fatalf("the directory still places the character: %v", got)
	}
}

func TestAnEventGoesToTheChannelsOfItsAudience(t *testing.T) {
	game := deliverygame.NewGame(
		testkit.World, deliverygame.NewDirectory(), deliverygametest.TextEncoder{},
	)
	public := game.Resolve(0, zonelayerevent.ChatMessageSent{})
	if len(public) != 1 {
		t.Fatalf("an event for everyone goes to %v, want the public channel", public)
	}
	if got := game.Resolve(0, zonelayerevent.EntityMoved{}); !slices.Equal(got, public) {
		t.Fatalf("an event for whoever sees an area goes to %v, want the public channel", got)
	}
	private := game.Resolve(0, worldevent.CharacterItemAdded{CharacterID: 7})
	if len(private) != 1 || slices.Equal(private, public) {
		t.Fatalf("an event for a character goes to %v, want its own channel", private)
	}
	other := game.Resolve(0, worldevent.CharacterItemAdded{CharacterID: 8})
	if slices.Equal(other, private) {
		t.Fatal("two characters have the same channel")
	}
	if nothing := game.Resolve(0, "not an event of the game"); nothing != nil {
		t.Fatalf("a value that declares no audience goes to %v", nothing)
	}
}
