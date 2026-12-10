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
	"github.com/huykingsofm/project-b/server/adapters/deliverygamecluster"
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
	directory *deliverygame.CharacterDirectory
	game      *deliverygame.Game
	released  *deliverygame.ReleasedCharacterSender
	accounts  *deliverygametest.Accounts
	store     *stable.StateStore
}

func aWorldWhoseEventsGoToAHub(t *testing.T) theWorld {
	t.Helper()
	store := stable.NewStateStore()
	directory := deliverygame.NewCharacterDirectory()
	commands := deliverygamecluster.NewCharacterCommandSender()
	accounts := deliverygametest.NewAccounts()
	released := deliverygame.NewReleasedCharacterSender(directory, commands, accounts)
	game := deliverygame.NewGame(
		testkit.World, directory, deliverygametest.TextEncoder{}, released,
	)
	hub, err := delivery.NewHub(delivery.HubConfig[state.Tags]{
		Tags: game, ClaimObserver: game, Subscriptions: game, Routes: game, EventEncoder: game,
		Views: game, LatestCopySource: store, StateEvery: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	released.SetClaimHolders(hub)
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
	cluster := testkit.NewCluster(t, o, 0)
	commands.SetCluster(cluster.Cluster)
	return theWorld{
		cluster: cluster, hub: hub, directory: directory, game: game, released: released,
		accounts: accounts, store: store,
	}
}

// subscribedTo reads what the connection is given until nothing comes for a while, and returns the
// engines it subscribes to at the end, each with the generation, and the states it was given.
func subscribedTo(
	t *testing.T, connection *delivery.Connection,
) (map[sim.StateID]uint64, map[sim.StateID]string) {
	t.Helper()
	subscribing, states := map[sim.StateID]uint64{}, map[sim.StateID]string{}
	for {
		select {
		case d := <-connection.Out():
			switch d := d.(type) {
			case delivery.SubscribedFrame:
				subscribing[d.Engine] = d.Generation
			case delivery.UnsubscribedFrame:
				delete(subscribing, d.Engine)
			case delivery.StateReadyFrame:
				states[d.Engine] = string(d.View)
			case delivery.StateRefusedFrame:
				t.Fatalf("a state was refused: %+v", d)
			}
		case <-time.After(150 * time.Millisecond):
			return subscribing, states
		}
	}
}

func enginesOf(subscribing map[sim.StateID]uint64) []sim.StateID {
	engines := make([]sim.StateID, 0, len(subscribing))
	for engine := range subscribing {
		engines = append(engines, engine)
	}
	slices.Sort(engines)
	return engines
}

func TestTheCharacterDirectoryThatTheEventsKeepIsTheOneThatIsReadFromTheCopies(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	join(t, w, 31, "An")
	join(t, w, 32, "Binh")
	testkit.Enter(t, w.cluster, testkit.Zone2, 3, "Cuong")
	w.hub.WaitUntilCaughtUp()

	read := deliverygame.NewCharacterDirectory()
	read.LoadFromCopies(
		w.store, testkit.World, []sim.StateID{testkit.Layer1, testkit.Layer2, testkit.Layer3},
	)

	for _, player := range []state.PlayerID{31, 32} {
		kept, _ := w.directory.CharacterOfPlayer(player)
		loaded, ok := read.CharacterOfPlayer(player)
		if !ok || kept == 0 || kept != loaded {
			t.Fatalf("the player %d plays %d by the events, %d by the copies", player, kept, loaded)
		}
	}
	for _, id := range []state.CharacterID{1, 2, 3} {
		kept, loaded := w.directory.TagsOfCharacter(id).All(), read.TagsOfCharacter(id).All()
		if len(kept) != 2 || !slices.Equal(kept, loaded) { // zone, zonelayer
			t.Fatalf("the character %d is %v by the events and %v by the copies", id, kept, loaded)
		}
	}
	tags := w.directory.TagsOfCharacter(3)
	if layer, _ := tags.IDOfKind(state.ZoneLayerTagKind); layer != uint64(testkit.Layer3) {
		t.Fatalf("the character 3 is in the zonelayer %d, want %d", layer, testkit.Layer3)
	}
}

func TestAConnectionThatHoldsACharacterSubscribesToItsWorldZoneAndZonelayerAndIsTold(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	join(t, w, 31, "An")
	join(t, w, 32, "Binh")
	w.hub.WaitUntilCaughtUp()

	c := w.hub.Open()
	claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(31)}
	if err := w.hub.Takeover(c, claims); err != nil {
		t.Fatal(err)
	}
	subscribing, _ := subscribedTo(t, c)
	want := []sim.StateID{testkit.World, testkit.Zone1, testkit.Layer1}
	if got := enginesOf(subscribing); !slices.Equal(got, want) {
		t.Fatalf("the connection subscribes to %v, want %v", got, want)
	}
	for engine, generation := range subscribing {
		w.hub.RequestState(c, engine, generation, 0)
	}
	_, states := subscribedTo(t, c)

	wantStates := map[sim.StateID]string{
		testkit.World:  "world",
		testkit.Zone1:  "zone map=40x20 exits=1",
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
	// a character that walks the 512 units to the exit within the steps below
	testkit.SetConfig(t, w.cluster, map[string]string{"player.stats.walk_speed_per_second": "15"})
	testkit.Steps(t, w.cluster, 3)
	join(t, w, 31, "An")
	w.cluster.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterMoveToCommand{
			CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
		},
	)
	testkit.Steps(t, w.cluster, 40)
	w.hub.WaitUntilCaughtUp()
	c := w.hub.Open()
	claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(31)}
	if err := w.hub.Takeover(c, claims); err != nil {
		t.Fatal(err)
	}
	if subscribing, _ := subscribedTo(t, c); !slices.Equal(
		enginesOf(subscribing), []sim.StateID{testkit.World, testkit.Zone1, testkit.Layer1},
	) {
		t.Fatalf("before the exit the connection subscribes to %v", enginesOf(subscribing))
	}

	w.cluster.ZoneLayer(testkit.Layer1).SendCommand(command.ZoneLayerCharacterExitToCommand{
		CharacterID: 1, ExitEntityID: testkit.EastExit,
	})
	testkit.Steps(t, w.cluster, 10)
	w.hub.WaitUntilCaughtUp()

	// the engines it subscribed to before are told, so the whole of what it subscribes to is read
	// again
	subscribing := map[sim.StateID]uint64{
		testkit.World: 1, testkit.Zone1: 1, testkit.Layer1: 1,
	}
	for {
		select {
		case d := <-c.Out():
			switch d := d.(type) {
			case delivery.SubscribedFrame:
				subscribing[d.Engine] = d.Generation
			case delivery.UnsubscribedFrame:
				delete(subscribing, d.Engine)
			}
			continue
		case <-time.After(150 * time.Millisecond):
		}
		break
	}
	want := []sim.StateID{testkit.World, testkit.Zone2, testkit.Layer3}
	if got := enginesOf(subscribing); !slices.Equal(got, want) {
		t.Fatalf("after the exit the connection subscribes to %v, want %v", got, want)
	}
}

func TestAZonelayerThatRetiresIsLetGoOfByTheConnectionAndTheCharacterDirectory(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	join(t, w, 31, "An")
	w.hub.WaitUntilCaughtUp()
	c := w.hub.Open()
	claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(31)}
	if err := w.hub.Takeover(c, claims); err != nil {
		t.Fatal(err)
	}
	subscribedTo(t, c)

	w.hub.EngineRetired(testkit.Layer1)
	w.hub.WaitUntilCaughtUp()

	subscribing := map[sim.StateID]uint64{testkit.World: 1, testkit.Zone1: 1, testkit.Layer1: 1}
	for len(c.Out()) > 0 {
		if gone, ok := (<-c.Out()).(delivery.UnsubscribedFrame); ok {
			delete(subscribing, gone.Engine)
		}
	}
	// the character is in no place now, so the connection keeps its world only
	if got, want := enginesOf(subscribing), []sim.StateID{testkit.World}; !slices.Equal(got, want) {
		t.Fatalf("the connection subscribes to %v after its zonelayer retired, want %v", got, want)
	}
	if got := w.directory.TagsOfCharacter(1).All(); len(got) != 0 {
		t.Fatalf("the directory still places the character: %v", got)
	}
}

func TestAnEventGoesToTheChannelsOfItsAudience(t *testing.T) {
	directory := deliverygame.NewCharacterDirectory()
	game := deliverygame.NewGame(
		testkit.World, directory, deliverygametest.TextEncoder{},
		deliverygame.NewReleasedCharacterSender(
			directory, deliverygamecluster.NewCharacterCommandSender(),
			deliverygametest.NewAccounts(),
		),
	)
	public := slices.Clone(game.Resolve(0, zonelayerevent.ChatMessageSent{}))
	if len(public) != 1 {
		t.Fatalf("an event for everyone goes to %v, want the public channel", public)
	}
	if got := game.Resolve(0, zonelayerevent.EntityMoved{}); len(got) != 0 {
		t.Fatalf("an event for whoever sees a point that no one sees goes to %v, want none", got)
	}
	private := slices.Clone(
		game.Resolve(0, zonelayerevent.CharacterInventorySlotChanged{CharacterID: 7}),
	)
	if len(private) != 1 || slices.Equal(private, public) {
		t.Fatalf("an event for a character goes to %v, want its own channel", private)
	}
	other := game.Resolve(0, zonelayerevent.CharacterInventorySlotChanged{CharacterID: 8})
	if slices.Equal(other, private) {
		t.Fatal("two characters have the same channel")
	}
	if nothing := game.Resolve(0, "not an event of the game"); nothing != nil {
		t.Fatalf("a value that declares no audience goes to %v", nothing)
	}
}

func TestAnEventOfWhatAGroupSeesGoesToTheChannelOfTheGroupOnceAndAConnectionOfItSubscribesToIt(
	t *testing.T,
) {
	directory := deliverygame.NewCharacterDirectory()
	game := deliverygame.NewGame(
		testkit.World, directory, deliverygametest.TextEncoder{},
		deliverygame.NewReleasedCharacterSender(
			directory, deliverygamecluster.NewCharacterCommandSender(),
			deliverygametest.NewAccounts(),
		),
	)
	enter := func(id state.CharacterID, x int32, group state.Group) {
		game.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
			CharacterID: id, EntityID: state.EntityID(id), ZoneID: testkit.Zone1,
			Pos:   state.Vec{X: x},
			Stats: state.CharacterStats{Radius: 24, SightUnits: 500}, Group: group,
		})
	}
	together := state.Group{ID: 9, ShareSight: true}
	enter(1, 0, together)
	enter(2, 3000, together)
	enter(3, 6000, state.Group{})
	game.ApplyEvent(testkit.World, worldevent.PlayerCharacterCreated{PlayerID: 31, CharacterID: 1})
	game.ApplyEvent(testkit.World, worldevent.PlayerCharacterCreated{PlayerID: 33, CharacterID: 3})

	appeared := func(x int32) zonelayerevent.ItemAppeared {
		at := state.Vec{X: x}
		return zonelayerevent.ItemAppeared{
			Pos: at, Footprint: state.Footprint{{Min: at, Max: at}},
			Visibility: state.VisibleInSight,
		}
	}
	first := slices.Clone(game.Resolve(testkit.Layer1, appeared(100)))
	second := slices.Clone(game.Resolve(testkit.Layer1, appeared(3100)))
	alone := slices.Clone(game.Resolve(testkit.Layer1, appeared(6100)))
	if len(first) != 1 || !slices.Equal(first, second) {
		t.Fatalf("what two of a group see goes to %v and %v, want the group", first, second)
	}
	if len(alone) != 1 || slices.Equal(alone, first) {
		t.Fatalf("what a character in no group sees goes to %v, want its own channel", alone)
	}
	if got := game.Resolve(testkit.Layer1, appeared(1500)); len(got) != 0 {
		t.Fatalf("what no one sees goes to %v", got)
	}

	subscribesTo := func(playerID uint64, key delivery.ChannelKey) bool {
		claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(state.PlayerID(playerID))}
		channels := game.ChannelsOf(claims)
		return slices.ContainsFunc(channels, func(c delivery.Channel) bool {
			return c.Engine == testkit.Layer1 && c.Key == key
		})
	}
	if !subscribesTo(31, first[0]) {
		t.Fatal("a character of the group does not subscribe to the channel of the group")
	}
	if subscribesTo(33, first[0]) || !subscribesTo(33, alone[0]) {
		t.Fatal("the connection of a character in no group must subscribe to its own channel only")
	}
}

func TestAGroupIsToldThatItsCharacterLeftThoughNoOtherOfItSawTheBodyAndTheDirectoryForgotIt(
	t *testing.T,
) {
	directory := deliverygame.NewCharacterDirectory()
	game := deliverygame.NewGame(
		testkit.World, directory, deliverygametest.TextEncoder{},
		deliverygame.NewReleasedCharacterSender(
			directory, deliverygamecluster.NewCharacterCommandSender(),
			deliverygametest.NewAccounts(),
		),
	)
	together := state.Group{ID: 9, ShareSight: true}
	for _, c := range []struct {
		id state.CharacterID
		x  int32
	}{{1, 0}, {2, 3000}} {
		game.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
			CharacterID: c.id, EntityID: state.EntityID(c.id), ZoneID: testkit.Zone1,
			Pos:   state.Vec{X: c.x},
			Stats: state.CharacterStats{Radius: 24, SightUnits: 500}, Group: together,
		})
	}
	left := zonelayerevent.CharacterLeft{
		EntityID: 1, CharacterID: 1, At: state.Vec{X: 0}, LeftTheWorld: true,
		SeenBy: []state.SightOwner{state.SightOwnerOfGroup(together.ID)},
	}
	game.ApplyEvent(testkit.Layer1, left) // the hub takes the event in before it says where it goes
	if got := game.Resolve(testkit.Layer1, left); len(got) != 1 {
		t.Fatalf("the leaving of a body goes to %v, want the channel of the group", got)
	}
}
