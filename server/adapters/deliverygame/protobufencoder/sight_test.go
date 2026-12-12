package protobufencoder_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/deliverygametest"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/protobufencoder"
	"github.com/huykingsofm/project-b/server/adapters/deliverygamecluster"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/server/gateway/frames"
)

// The tests of sight run the real cluster, the real hub and the real encoder, and a client of the
// protocol that follows the rules of the client (keep the frames, ask for a state, apply the ones
// after it) for each player, on a map of 400 by 400 cells (6,400 units) where the characters walk
// at
// 10 units a tick, and compare what each client holds with what the state of the zonelayer says it
// may see.

const (
	sightMapCells  = 400
	sightMapUnits  = sightMapCells * 16
	sightPerTick   = 10
	sightTickMs    = 50
	sightPerSecond = sightPerTick * 1000 / sightTickMs
)

var sightSpawn = state.Vec{X: 96, Y: 160}

// sightWorld is the world of a test of sight: a zone with one zonelayer, on the big map, and the
// hub
// that carries what the engines tell to the clients.
type sightWorld struct {
	t         testing.TB
	cluster   *testkit.Cluster
	hub       *delivery.Hub[state.Tags]
	directory *deliverygame.CharacterDirectory
	store     *stable.StateStore
	layer     sim.StateID
	clients   []*sightClient
}

func newSightWorld(t testing.TB, players int, statics []state.StaticSpec) *sightWorld {
	t.Helper()
	return newSightWorldSeeing(t, players, statics, 1024)
}

// newSightWorldSeeing is newSightWorld with the sight that the characters begin with.
func newSightWorldSeeing(
	t testing.TB, players int, statics []state.StaticSpec, sight int,
) *sightWorld {
	t.Helper()
	return newSightWorldInGroups(t, players, statics, sight, 0)
}

// newSightWorldInGroups is newSightWorldSeeing with the players in groups of `groupSize` (one after
// the other: the first group holds the first players), which share their sight; a group size of 0
// or 1 puts no one in a group.
func newSightWorldInGroups(
	t testing.TB, players int, statics []state.StaticSpec, sight, groupSize int,
) *sightWorld {
	t.Helper()
	store := stable.NewStateStore()
	directory := deliverygame.NewCharacterDirectory()
	commands := deliverygamecluster.NewCharacterCommandSender()
	released := deliverygame.NewReleasedCharacterSender(
		directory, commands, deliverygametest.NewAccounts(),
	)
	game := deliverygame.NewGame(testkit.World, directory, protobufencoder.Encoder{}, released)
	hub, err := delivery.NewHub(delivery.HubConfig[state.Tags]{
		Tags: game, ClaimObserver: game, Subscriptions: game, Routes: game, EventEncoder: game,
		Views: game, LatestCopySource: store, StateEvery: time.Millisecond,
		StateBuildsPerRound: 1000, QueueSize: 1 << 20,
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
	overrides := map[string]string{
		"player.stats.walk_speed_per_second": fmt.Sprint(sightPerSecond),
		"player.stats.sight_units":           fmt.Sprint(sight),
	}
	o := testkit.Options(t, 7)
	o.Emitter, o.StableStore = hub, store
	o.InitialConfig = testkit.ConfigSnapshotWith(t, overrides)
	cluster := testkit.Make(t, o, testkit.ConfigStoreWith(t, overrides), testkit.ZoneSpec{
		Tiles:   tilemaptest.New(t, sightMapCells, sightMapCells, sightSpawn, nil),
		Statics: statics,
		Layers:  []testkit.LayerSpec{{Capacity: int32(players + 10)}},
		TickMs:  sightTickMs,
	})
	commands.SetCluster(cluster.Cluster)
	released.SetClaimHolders(hub)
	w := &sightWorld{
		t: t, cluster: cluster, hub: hub, directory: directory, store: store, layer: testkit.Layer1,
	}
	creates := make([]command.WorldPlayerCharacterCreateCommand, players)
	for i := range players {
		var group state.GroupID
		if groupSize > 1 {
			group = state.GroupID(i/groupSize + 1)
		}
		w.clients = append(w.clients, w.attach(state.PlayerID(100+i)))
		creates[i] = command.WorldPlayerCharacterCreateCommand{
			PlayerID: state.PlayerID(100 + i), Name: "p", GroupID: group, LookID: 1, StartZone: 1,
		}
	}
	testkit.EnterPlayers(t, cluster, creates...)
	w.run(12 + players/20)
	for i, c := range w.clients {
		got, _ := directory.CharacterOfPlayer(c.player)
		if got != state.CharacterID(i+1) {
			t.Fatalf("the player %d plays the character %d, want %d", c.player, got, i+1)
		}
		c.character = got
	}
	return w
}

// attach opens a connection that holds the player, before the world is asked for its character.
func (sightWorld *sightWorld) attach(player state.PlayerID) *sightClient {
	c := &sightClient{
		w: sightWorld, player: player, conn: sightWorld.hub.Open(),
		engines: map[uint64]*engineRecord{},
		moves:   map[uint64]int{},
	}
	claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(player)}
	if err := sightWorld.hub.Takeover(c.conn, claims); err != nil {
		sightWorld.t.Fatal(err)
	}
	return c
}

// run steps the engines n ticks and lets every client read what it is given.
func (sightWorld *sightWorld) run(n int) {
	sightWorld.t.Helper()
	testkit.Steps(sightWorld.t, sightWorld.cluster, n)
	sightWorld.settle()
}

// settle lets the hub catch up and every client read what it is given and ask for its states, until
// nothing more comes.
func (sightWorld *sightWorld) settle() {
	sightWorld.t.Helper()
	for range 2 {
		sightWorld.hub.WaitUntilCaughtUp()
		for _, c := range sightWorld.clients {
			c.pump()
		}
	}
}

// walk sends a character through a point.
func (sightWorld *sightWorld) walk(character state.CharacterID, to state.Vec) {
	zoneLayer := sightWorld.cluster.ZoneLayer(sightWorld.layer)
	zoneLayer.SendCommand(command.ZoneLayerCharacterMoveToCommand{
		CharacterID: character, Points: []state.Vec{to},
	})
}

// bodyOf is the entity that is the body of a character.
func (sightWorld *sightWorld) bodyOf(character state.CharacterID) state.EntityID {
	layer := sightWorld.store.LatestCopy(sightWorld.layer).(*zonelayer.State)
	body, _ := layer.CharacterEntityByCharacterID(character)
	return body.ID()
}

// positionOf is where the body of a character is.
func (sightWorld *sightWorld) positionOf(character state.CharacterID) state.Vec {
	layer := sightWorld.store.LatestCopy(sightWorld.layer).(*zonelayer.State)
	body, _ := layer.CharacterEntityByCharacterID(character)
	return body.Position()
}

// truth is what a client may see, by the state of the zonelayer.
func (sightWorld *sightWorld) truth(c *sightClient) map[uint64]state.EntityView {
	layer := sightWorld.store.LatestCopy(sightWorld.layer).(*zonelayer.State)
	tags := state.NewTags(sightWorld.directory.TagsOfPlayer(c.player)...)
	want := map[uint64]state.EntityView{}
	for _, e := range layer.View(tags).Entities {
		want[uint64(e.ID)] = e
	}
	return want
}

// check fails the test when what a client holds is not what it may see.
func (sightWorld *sightWorld) check(c *sightClient, when string) {
	sightWorld.t.Helper()
	got := c.entities(sightWorld.layer)
	want := sightWorld.truth(c)
	for id, e := range want {
		held, ok := got[id]
		if !ok {
			sightWorld.t.Fatalf(
				"%s: the player %d does not hold the entity %d (%+v) that it may see",
				when, c.player, id, e)
		}
		if held.GetPos().GetX() != e.Pos.X || held.GetPos().GetY() != e.Pos.Y {
			sightWorld.t.Fatalf("%s: the player %d holds the entity %d at %v, want %+v",
				when, c.player, id, held.GetPos(), e.Pos)
		}
		if e.Kind == state.CharacterKindID && held.GetCharacter().GetHealth() != e.Health {
			sightWorld.t.Fatalf("%s: the player %d holds the health %d of the entity %d, want %d",
				when, c.player, held.GetCharacter().GetHealth(), id, e.Health)
		}
	}
	for id := range got {
		if _, ok := want[id]; !ok {
			sightWorld.t.Fatalf("%s: the player %d holds the entity %d that it may not see",
				when, c.player, id)
		}
	}
}

func (sightWorld *sightWorld) checkAll(when string) {
	sightWorld.t.Helper()
	for _, c := range sightWorld.clients {
		sightWorld.check(c, when)
	}
}

// sightClient is a client of the protocol: for each engine it subscribes to, it keeps the frames
// until it has a state, drops the ones that the state holds and applies the others.
type sightClient struct {
	w         *sightWorld
	player    state.PlayerID
	character state.CharacterID
	conn      *delivery.Connection
	engines   map[uint64]*engineRecord
	// subscriptions counts the Subscribed frames of each engine: a new one is a new generation.
	subscriptions map[uint64]int
	// moves counts the EntityMoved that were told of each entity.
	moves map[uint64]int
	chats []string
	// asked is how many states were asked for and not answered yet
	asked int
}

type engineRecord struct {
	generation uint64
	synced     bool
	stateTick  uint64
	kept       []*transportv1.EventBatch
	entities   map[uint64]*gamev1.Entity
	seen       map[uint64]map[uint32]bool
}

func (sightClient *sightClient) entities(engine sim.StateID) map[uint64]*gamev1.Entity {
	if r := sightClient.engines[uint64(engine)]; r != nil {
		return r.entities
	}
	return nil
}

func (sightClient *sightClient) subscribed(engine sim.StateID) int {
	return sightClient.subscriptions[uint64(engine)]
}

// pump reads what the connection was given: what is there, and then the answers to the states that
// it asked for.
func (sightClient *sightClient) pump() {
	t := sightClient.w.t
	t.Helper()
	for {
		var frame delivery.Frame
		select {
		case frame = <-sightClient.conn.Out():
		default:
			if sightClient.asked == 0 {
				return
			}
			select {
			case frame = <-sightClient.conn.Out():
			case <-time.After(5 * time.Second):
				t.Fatalf("the player %d was not answered %d states", sightClient.player,
					sightClient.asked)
			}
		}
		bytes, err := frames.AppendServerFrame(nil, frame)
		if err != nil {
			t.Fatal(err)
		}
		var serverFrame transportv1.ServerFrame
		if err := proto.Unmarshal(bytes, &serverFrame); err != nil {
			t.Fatalf("a frame is not a ServerFrame: %v", err)
		}
		sightClient.take(&serverFrame)
	}
}

func (sightClient *sightClient) take(frame *transportv1.ServerFrame) {
	t := sightClient.w.t
	switch body := frame.Body.(type) {
	case *transportv1.ServerFrame_Subscribed:
		engine := body.Subscribed.EngineId
		if sightClient.subscriptions == nil {
			sightClient.subscriptions = map[uint64]int{}
		}
		sightClient.subscriptions[engine]++
		r := sightClient.engines[engine]
		if r == nil {
			r = &engineRecord{entities: map[uint64]*gamev1.Entity{}}
			sightClient.engines[engine] = r
		}
		// what the client holds stays as it was until the state of the new generation comes
		r.generation, r.synced, r.kept = body.Subscribed.Generation, false, nil
		r.seen = map[uint64]map[uint32]bool{}
		sightClient.asked++
		sightClient.w.hub.RequestState(sightClient.conn, sim.StateID(engine), r.generation, 0)
	case *transportv1.ServerFrame_Unsubscribed:
		delete(sightClient.engines, body.Unsubscribed.EngineId)
	case *transportv1.ServerFrame_State:
		sightClient.asked--
		r := sightClient.engines[body.State.EngineId]
		if r == nil || body.State.Generation != r.generation {
			return
		}
		var view gamev1.EngineView
		if err := proto.Unmarshal(body.State.View, &view); err != nil {
			t.Fatalf("a state is not an EngineView: %v", err)
		}
		r.entities = map[uint64]*gamev1.Entity{}
		for _, e := range view.GetZonelayer().GetEntities() {
			r.entities[e.EntityId] = e
		}
		r.synced, r.stateTick = true, body.State.Tick
		kept := r.kept
		r.kept = nil
		for _, batch := range kept {
			sightClient.apply(r, batch)
		}
	case *transportv1.ServerFrame_Batch:
		r := sightClient.engines[body.Batch.EngineId]
		if r == nil || body.Batch.Generation != r.generation {
			return
		}
		if !r.synced {
			r.kept = append(r.kept, body.Batch)
			return
		}
		sightClient.apply(r, body.Batch)
	case *transportv1.ServerFrame_StateRefusal:
		sightClient.asked--
		// a state of a generation that is not the current one is refused: the client has been told
		// of the new generation, and asks again
		stale := transportv1.StateRefusalReason_STATE_REFUSAL_REASON_STALE_GENERATION
		if body.StateRefusal.Reason != stale {
			t.Fatalf("a state was refused: %v", body.StateRefusal)
		}
	}
}

// apply is what the client does with the events of a tick of an engine that is synced: it drops
// what the state holds, orders the events of the tick by their numbers, and drops one that came
// twice.
func (sightClient *sightClient) apply(r *engineRecord, batch *transportv1.EventBatch) {
	if batch.Tick <= r.stateTick {
		return
	}
	events := slices.Clone(batch.Events)
	sort.SliceStable(events, func(i, j int) bool { return events[i].Number < events[j].Number })
	if r.seen[batch.Tick] == nil {
		r.seen[batch.Tick] = map[uint32]bool{}
	}
	for _, event := range events {
		if r.seen[batch.Tick][event.Number] {
			continue
		}
		r.seen[batch.Tick][event.Number] = true
		var message gamev1.ServerMessage
		if err := proto.Unmarshal(event.Message, &message); err != nil {
			sightClient.w.t.Fatalf("an event is not a ServerMessage: %v", err)
		}
		sightClient.applyMessage(r, &message)
	}
}

func (sightClient *sightClient) applyMessage(r *engineRecord, message *gamev1.ServerMessage) {
	switch {
	case message.GetEntityAppeared() != nil:
		e := message.GetEntityAppeared().Entity
		r.entities[e.EntityId] = proto.Clone(e).(*gamev1.Entity)
	case message.GetEntityDisappeared() != nil:
		delete(r.entities, message.GetEntityDisappeared().EntityId)
	case message.GetEntityMoved() != nil:
		moved := message.GetEntityMoved()
		sightClient.moves[moved.EntityId]++
		if e, ok := r.entities[moved.EntityId]; ok {
			e.Pos = moved.Path[len(moved.Path)-1]
		}
	case message.GetHealthChanged() != nil:
		changed := message.GetHealthChanged()
		if e, ok := r.entities[changed.EntityId]; ok && e.GetCharacter() != nil {
			e.GetCharacter().Health = changed.Health
		}
	case message.GetChatMessage() != nil:
		sightClient.chats = append(sightClient.chats, message.GetChatMessage().Text)
	}
}

// canSee reports whether some position of the box is within the sight of the character of a
// client, from its body: an entity is seen as soon as a part of it is.
func (sightWorld *sightWorld) canSee(c *sightClient, target state.Rect) bool {
	layer := sightWorld.store.LatestCopy(sightWorld.layer).(*zonelayer.State)
	character, _ := layer.CharacterByID(c.character)
	return zonelayer.SeesSome(sightWorld.positionOf(c.character), character.Stats().SightUnits,
		target)
}

func TestAClientHoldsWhatItsSightReachesAndNothingFartherAway(t *testing.T) {
	w := newSightWorld(t, 2, nil)
	near, far := w.clients[0], w.clients[1]
	body2 := uint64(w.bodyOf(far.character))
	w.checkAll("at the start")
	if _, ok := near.entities(w.layer)[body2]; !ok {
		t.Fatal("the two characters stand at the spawn and do not see each other")
	}

	w.walk(far.character, state.Vec{X: 3500, Y: 3200})
	for i := range 60 {
		w.run(10)
		w.checkAll(fmt.Sprintf("while the second walks away, tick %d", i))
	}
	if at := w.positionOf(far.character); at != (state.Vec{X: 3500, Y: 3200}) {
		t.Fatalf("the second character is at %+v, want it at the end of its walk", at)
	}
	if _, ok := near.entities(w.layer)[body2]; ok {
		t.Error("the first client still holds the character that is far away")
	}
	if got := len(far.entities(w.layer)); got != 1 {
		t.Errorf("the second client holds %d entities, want only itself", got)
	}

	// what happens far away is not told: the second walks about and the first is told nothing of it
	before := near.moves[body2]
	for _, to := range []state.Vec{{X: 3800, Y: 3200}, {X: 3800, Y: 3500}, {X: 3500, Y: 3500}} {
		w.walk(far.character, to)
		w.run(40)
	}
	if after := near.moves[body2]; after != before {
		t.Errorf("the first client was told %d moves of a character it cannot see", after-before)
	}
	w.checkAll("at the end")
}

func TestAClientIsToldOfWhatComesIntoItsSightWithoutAskingForAnotherState(t *testing.T) {
	w := newSightWorld(t, 2, nil)
	still, comer := w.clients[0], w.clients[1]
	body2 := uint64(w.bodyOf(comer.character))
	// the second goes far away, and comes back
	w.walk(comer.character, state.Vec{X: 3500, Y: 3200})
	w.run(420)
	if _, ok := still.entities(w.layer)[body2]; ok {
		t.Fatal("the first client still holds the second, far away")
	}
	generations := still.subscribed(w.layer)
	w.walk(comer.character, state.Vec{X: 300, Y: 300})
	appeared := false
	for i := range 80 {
		w.run(10)
		w.checkAll(fmt.Sprintf("while the second comes back, tick %d", i))
		_, holds := still.entities(w.layer)[body2]
		appeared = appeared || holds
	}
	if !appeared {
		t.Error("the second never came into the sight of the first")
	}
	if still.subscribed(w.layer) != generations {
		t.Errorf("the first client, which did not move, was given %d new generations",
			still.subscribed(w.layer)-generations)
	}
}

func TestWhatEveryoneSeesIsHeldByEveryClientAndWhatOnlySightSeesIsNot(t *testing.T) {
	pillar := func(x, y int32, visibility state.Visibility) state.StaticSpec {
		return state.StaticSpec{
			TypeID: 1, Origin: state.Vec{X: x, Y: y}, Width: 2, Height: 2, Scale: 1000,
			Collision: []state.CellOffset{{DX: 0, DY: 0}}, Visibility: visibility,
		}
	}
	w := newSightWorld(t, 2, []state.StaticSpec{
		pillar(5000, 5000, state.VisibleToAll), pillar(6000, 300, state.VisibleToAll),
		pillar(5200, 5200, state.VisibleInSight),
	})
	for _, c := range w.clients {
		statics := 0
		for _, e := range c.entities(w.layer) {
			if e.Kind == gamev1.EntityKind_ENTITY_KIND_STATIC {
				statics++
			}
		}
		if statics != 2 {
			t.Errorf("the player %d holds %d static entities at the start, want the 2 that all see",
				c.player, statics)
		}
	}
	w.walk(w.clients[1].character, state.Vec{X: 5100, Y: 5100})
	w.run(600)
	w.checkAll("when the second is at the pillars")
	statics := 0
	for _, e := range w.clients[1].entities(w.layer) {
		if e.Kind == gamev1.EntityKind_ENTITY_KIND_STATIC {
			statics++
		}
	}
	if statics != 3 {
		t.Errorf("the second client holds %d static entities beside the pillars, want 3", statics)
	}
}

func TestChatInAZonelayerIsToldToEveryoneWhateverTheirSight(t *testing.T) {
	w := newSightWorld(t, 3, nil)
	w.walk(w.clients[2].character, state.Vec{X: 3500, Y: 3200})
	w.run(420)
	w.cluster.ZoneLayer(w.layer).SendCommand(command.ZoneLayerChatSendCommand{
		FromID: w.clients[0].character, Text: "hello",
	})
	w.run(4)
	for _, c := range w.clients {
		if !slices.Contains(c.chats, "hello") {
			t.Errorf("the player %d, at %+v, was not told the chat of the zonelayer", c.player,
				w.positionOf(c.character))
		}
	}
}

func TestACrowdThatWalksAtRandomKeepsEveryClientEqualToWhatItMaySee(t *testing.T) {
	const players = 30
	w := newSightWorld(t, players, nil)
	r := rand.New(rand.NewPCG(3, 4))
	holds := 0
	for round := range 12 {
		for _, c := range w.clients {
			w.walk(c.character, state.Vec{
				X: 200 + r.Int32N(sightMapUnits-400), Y: 200 + r.Int32N(sightMapUnits-400),
			})
		}
		for step := range 12 {
			w.run(5)
			w.checkAll(fmt.Sprintf("round %d step %d", round, step))
		}
		for _, c := range w.clients {
			holds += len(c.entities(w.layer))
		}
	}
	// nobody is told of everyone: on average a client holds a part of the crowd
	if average := float64(holds) / float64(12*players); average > players*3/4 {
		t.Errorf("a client holds %.1f of %d characters on average: sight does not narrow",
			average, players)
	}
}

func TestEveryEntityThatIsToldIsInTheSightOfTheClient(t *testing.T) {
	w := newSightWorld(t, 12, nil)
	r := rand.New(rand.NewPCG(9, 10))
	for range 8 {
		for _, c := range w.clients {
			w.walk(c.character, state.Vec{X: 200 + r.Int32N(2400), Y: 200 + r.Int32N(2400)})
		}
		w.run(60)
		for _, c := range w.clients {
			for id, e := range c.entities(w.layer) {
				if e.Kind == gamev1.EntityKind_ENTITY_KIND_STATIC {
					continue
				}
				at := state.Vec{X: e.Pos.X, Y: e.Pos.Y}
				if !w.canSee(c, state.Rect{Min: at, Max: at}.Grown(e.Radius)) {
					t.Fatalf("the player %d holds the entity %d at %+v, outside its sight",
						c.player, id, at)
				}
			}
		}
	}
}
