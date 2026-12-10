package testkit

import (
	"github.com/huykingsofm/project-b/platform/config/configtest"
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/cluster/stepping"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
)

// The IDs of the states of the world that NewCluster makes. The cluster gives the numbers 1, 2, 3
// of each type in the order of the requests.
var (
	World  = sim.NewStateID(state.WorldType, 1)
	Zone1  = sim.NewStateID(state.ZoneType, 1)
	Zone2  = sim.NewStateID(state.ZoneType, 2)
	Layer1 = sim.NewStateID(state.ZoneLayerType, 1)
	Layer2 = sim.NewStateID(state.ZoneLayerType, 2)
	Layer3 = sim.NewStateID(state.ZoneLayerType, 3)
	Hidden = sim.NewStateID(state.HiddenType, 1)
)

// EastExitPoint is the middle of the exit on the east edge of Zone1.
var EastExitPoint = state.Vec{X: 608, Y: 160}

// Zone1SouthPoint is the middle of the tile at the south edge of Zone1, below the spawn.
var Zone1SouthPoint = state.Vec{X: 96, Y: 288}

// EastExit is the ID of the exit on the east edge of Zone1, the first entity that the zone holds.
const EastExit state.EntityID = 1

// Options are what the cluster of the test world is made with, and what a replay of it needs: the
// seed, the queues of 256, and the codecs and the registry of the game with the fixtures of the
// tests, with the configuration of a test world and the values of the overrides on top. The event
// log, the emitter and the writer of checkpoints are the caller's to add.
func Options(t testing.TB, seed uint64, overrides ...map[string]string) engine.Options {
	t.Helper()
	codecs, engines, err := game.NewCodecsAndEngines()
	if err != nil {
		t.Fatal(err)
	}
	if err := registerFixtures(codecs); err != nil {
		t.Fatal(err)
	}
	return engine.Options{
		Seed: seed, QueueSize: 256, Codecs: codecs, Engines: engines,
		InitialConfig: configtest.Snapshot(
			t, append([]map[string]string{gameValues}, overrides...)...,
		),
	}
}

// Steps runs n ticks of every engine of the cluster, and fails the test when one fails.
func Steps(t testing.TB, cluster *Cluster, n int) {
	t.Helper()
	for range n {
		if err := cluster.Step(); err != nil {
			t.Fatal(err)
		}
	}
}

func Enter(
	t *testing.T,
	cluster *Cluster,
	zoneID sim.StateID,
	characterID state.CharacterID,
	name string,
) {
	t.Helper()
	EnterCharacter(t, cluster, zoneID, NewCharacter(characterID, name, 100, 1000, 0))
}

// EnterCharacter puts a character, as it is, in the world through a zone.
func EnterCharacter(
	t *testing.T, cluster *Cluster, zoneID sim.StateID, character zonelayerstate.Character,
) {
	t.Helper()
	if !cluster.Zone(zoneID).SendCommand(command.ZoneCharacterEnterCommand{Character: character}) {
		t.Fatal("zone queue full")
	}
	Steps(t, cluster, 4)
}

// EnterPlayers makes the character of each player and brings it into the world, as a client does
// with CreateCharacter and then JoinWorld, and returns the characters in the order of the commands.
// It steps the cluster while the queue of the world is full, and until the world has made every
// character; the characters stand in a zonelayer a few ticks after it returns.
func EnterPlayers(
	t testing.TB, cluster *Cluster, creates ...command.WorldPlayerCharacterCreateCommand,
) []state.CharacterID {
	t.Helper()
	for _, create := range creates {
		for !cluster.World.SendCommand(create) {
			Steps(t, cluster, 1)
		}
	}
	characterIDs := make([]state.CharacterID, len(creates))
	for index, create := range creates {
		for range 100 {
			if id, made := cluster.World.State().CharacterOfPlayer(create.PlayerID); made {
				characterIDs[index] = id
				break
			}
			Steps(t, cluster, 1)
		}
		if characterIDs[index] == 0 {
			t.Fatalf("the world made no character for the player %d", create.PlayerID)
		}
		join := command.WorldPlayerJoinCommand{
			PlayerID: create.PlayerID, CharacterID: characterIDs[index],
		}
		for !cluster.World.SendCommand(join) {
			Steps(t, cluster, 1)
		}
	}
	return characterIDs
}

// WalkToTheEastExit enters a character in Zone1 and walks it to the exit.
func WalkToTheEastExit(t *testing.T, cluster *Cluster, characterID state.CharacterID) {
	t.Helper()
	Enter(t, cluster, Zone1, characterID, "An")
	cluster.ZoneLayer(Layer1).SendCommand(
		command.ZoneLayerCharacterMoveToCommand{
			CharacterID: characterID, Points: []state.Vec{EastExitPoint},
		},
	)
	Steps(t, cluster, 40) // 512 units, 15 units a tick at most
}

// InventorySlotCount is how many slots the inventory of a character of NewCharacter has.
const InventorySlotCount = 20

// NewCharacter is a character of the values of a test, which are never invalid: a physical attack
// of 1, no defense, the normal attack, whose numbers are those of the configuration of a test world
// (a reach of 64 units with no weapon, the whole attack, a cooldown of 16 seconds), and an empty
// inventory of InventorySlotCount slots.
func NewCharacter(
	characterID state.CharacterID, name string, maxHealth, speed, radius int32,
) zonelayerstate.Character {
	stats := state.CharacterStats{
		MaxHealth: maxHealth, PhysicalAttack: 1, WalkSpeedPerSecond: speed, Radius: radius,
	}
	c, err := zonelayerstate.NewCharacterOfTemplate(characterID, state.CharacterTemplate{
		Name: name, Stats: stats, InventorySlotCount: InventorySlotCount,
		Skills: state.Skills{{ID: action.NormalAttackSkillID}},
	}, state.Group{}, 0)
	if err != nil {
		panic(err)
	}
	return c
}

// Cluster is the cluster of the test world: the engines of the platform and the ones of the game
// that a test reaches for by their IDs.
type Cluster struct {
	*cluster.Cluster
	World *engine.Engine[*worldstate.State]
}

// Make makes a world in the environment of the options, with its hidden engine (Hidden) and the
// zones given, by the commands of the game: the zones are numbered 1, 2, ... in the order given,
// and the zonelayers 1, 2, ... in the order of their zones, and the exits are put in once every
// zone is there. The world is the engine World. It has run until the world, the zones and the
// zonelayers know each other, and the zones have their exits. The store is the configuration of
// the cluster; nil makes an empty one.
func Make(
	t testing.TB, options engine.Options, store *config.Store, zones ...ZoneSpec,
) *Cluster {
	t.Helper()
	if store == nil {
		store = ConfigStore(t)
	}
	orchestrator, err := cluster.NewOrchestrator(logDirectory(options), store)
	if err != nil {
		t.Fatal(err)
	}
	cluster, err := cluster.NewCluster(engine.NewEnvironment(options), orchestrator, nil)
	if err != nil {
		t.Fatal(err)
	}
	coordinator := cluster.CoordinatorEngine()
	if !coordinator.SendCommand(sim.CreateEngineCommand{State: worldstate.NewState()}) {
		t.Fatal("the queue of the coordinator engine is full")
	}
	// the coordinator engine asks, the cluster makes the world, the coordinator engine takes the
	// answer, and the world runs
	var world *engine.Engine[*worldstate.State]
	for range 10 {
		if err := stepping.Step(cluster); err != nil {
			t.Fatal(err)
		}
		if world, _ = cluster.FindOfType[*worldstate.State](World); world != nil {
			break
		}
	}
	if world == nil {
		t.Fatalf("the world %v was not made", World)
	}
	c := &Cluster{Cluster: cluster, World: world}
	commands := []sim.Command[*worldstate.State]{command.WorldHiddenAddCommand{}}
	for _, z := range zones {
		add := command.WorldZoneAddCommand{Tiles: z.Tiles, Statics: z.Statics}
		if len(z.Spawners) > 0 {
			// a zone has a tick of its own, and its zonelayers tick so too, only for the monsters
			// that have to know it
			add.TickMs = z.TickMs
		}
		commands = append(commands, add)
	}
	for _, c := range commands {
		if !world.SendCommand(c) {
			t.Fatal("the queue of the world is full")
		}
	}
	// the world asks, the cluster makes the zones, and the world takes the answers
	Steps(t, c, 3)
	// each zone asks for its zonelayers, the cluster makes them, and the zone takes the answers
	for i, z := range zones {
		zone := c.Zone(sim.NewStateID(state.ZoneType, uint64(i+1)))
		if zone == nil {
			t.Fatalf("the zone %d was not made", i+1)
		}
		for _, l := range z.Layers {
			if !zone.SendCommand(command.ZoneZoneLayerCreateCommand{
				Capacity: l.Capacity, RegenEvery: l.RegenEvery,
			}) {
				t.Fatal("the queue of the zone is full")
			}
		}
	}
	Steps(t, c, 4)
	// the world joins the zones, and puts the spawners in them: it lists them now
	for i, z := range zones {
		for _, place := range z.Spawners {
			if !world.SendCommand(command.WorldZoneSpawnerAddCommand{
				ZoneID: sim.NewStateID(state.ZoneType, uint64(i+1)), Place: place,
			}) {
				t.Fatal("the queue of the world is full")
			}
		}
		for _, e := range z.Exits {
			from := sim.NewStateID(state.ZoneType, uint64(i+1))
			if !world.SendCommand(command.WorldZoneExitAddCommand{
				FromZoneID: from, Area: e.Area, ToZoneID: e.To, Arrival: e.Arrival,
			}) {
				t.Fatal("the queue of the world is full")
			}
		}
	}
	Steps(t, c, 3) // the world sends, the zone takes it
	return c
}

// NewCluster makes the test world in the environment of the options: Zone1 (Layer1 and Layer2, two
// characters each) and Zone2 (Layer3, one character), each map 10 by 5 tiles, with an exit on the
// east edge of Zone1 to Zone2 and one on the west edge of Zone2 back to Zone1. Every zonelayer
// heals every regenEvery ticks (0: never).
func NewCluster(t testing.TB, options engine.Options, regenEvery uint64) *Cluster {
	t.Helper()
	return NewClusterIn(t, options, nil, regenEvery)
}

// NewClusterIn is NewCluster with the configuration store of the cluster given.
func NewClusterIn(t testing.TB, options engine.Options, store *config.Store,
	regenEvery uint64) *Cluster {
	t.Helper()
	spawn := state.Vec{X: 96, Y: 160}
	// the east edge of Zone1 leads to the west of Zone2, and the west edge of Zone2 back
	east := ExitSpec{
		Area: tilemap.AreaOf(tilemap.Cell{X: 36, Y: 0}, tilemap.Cell{X: 39, Y: 19}), To: Zone2,
		Arrival: state.Vec{X: 96, Y: 160},
	}
	west := ExitSpec{
		Area: tilemap.AreaOf(tilemap.Cell{X: 0, Y: 0}, tilemap.Cell{X: 3, Y: 19}), To: Zone1,
		Arrival: state.Vec{X: 544, Y: 160},
	}
	return Make(t, options, store,
		ZoneSpec{
			Tiles: tilemaptest.New(t, 40, 20, spawn, nil),
			Layers: []LayerSpec{
				{Capacity: 2, RegenEvery: regenEvery}, {Capacity: 2, RegenEvery: regenEvery},
			},
			Exits: []ExitSpec{east},
		},
		ZoneSpec{
			Tiles:  tilemaptest.New(t, 40, 20, spawn, nil),
			Layers: []LayerSpec{{Capacity: 1, RegenEvery: regenEvery}},
			Exits:  []ExitSpec{west},
		},
	)
}

// NewWorld makes the test world with a memory log and a Recorder of what the engines tell their
// clients.
func NewWorld(
	t testing.TB, seed uint64, regenEvery uint64,
) (*Cluster, *Recorder, *eventlog.MemLog) {
	t.Helper()
	rec, eventLog := &Recorder{}, &eventlog.MemLog{}
	o := Options(t, seed)
	o.EventLog, o.Emitter = eventLog, rec
	return NewCluster(t, o, regenEvery), rec, eventLog
}

// Zone returns the engine of a zone, or nil.
func (cluster *Cluster) Zone(zoneID sim.StateID) *engine.Engine[*zonestate.State] {
	e, _ := cluster.FindOfType[*zonestate.State](zoneID)
	return e
}

// HiddenEngine returns the hidden engine of the world, or nil.
func (cluster *Cluster) HiddenEngine() *engine.Engine[*hiddenstate.State] {
	e, _ := cluster.FindOfType[*hiddenstate.State](Hidden)
	return e
}

// ZoneLayer returns the engine of a zonelayer, or nil.
func (cluster *Cluster) ZoneLayer(zoneLayerID sim.StateID) *engine.Engine[*zonelayerstate.State] {
	e, _ := cluster.FindOfType[*zonelayerstate.State](zoneLayerID)
	return e
}

// Step runs one tick of every engine, one after the other (see stepping.Step).
func (cluster *Cluster) Step() error { return stepping.Step(cluster.Cluster) }

// LayerSpec says how many characters a zonelayer holds and how often it heals them.
type LayerSpec struct {
	Capacity   int32
	RegenEvery uint64
}

// ExitSpec says an exit of a zone: the area (in units) that leads to the zone To, where a character
// comes out at Arrival.
type ExitSpec struct {
	Area    state.Rect
	To      sim.StateID
	Arrival state.Vec
}

// ZoneSpec says the map of a zone, its zonelayers and its exits.
type ZoneSpec struct {
	Tiles *tilemap.TileMap
	// Statics are the static entities that each zonelayer of the zone starts with.
	Statics []state.StaticSpec
	Layers  []LayerSpec
	Exits   []ExitSpec
	// TickMs is how long a tick of the zone and of its zonelayers is, in milliseconds; 0 gives them
	// none, and they count a tick as a second.
	TickMs uint32
	// Spawners are the places where monsters appear in the zone, in each of its zonelayers.
	Spawners []state.SpawnerPlace
}

// logDirectory is the directory that the event log of the options writes to, and empty for a log
// that does not write files: the orchestrator of the cluster stores its file there.
func logDirectory(options engine.Options) string {
	if directory, ok := options.EventLog.(interface{ Dir() string }); ok {
		return directory.Dir()
	}
	return ""
}
