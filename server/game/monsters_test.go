package game_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// monstersOf is the characters of the zonelayer that are monsters, by ID.
func monstersOf(layer *zonelayerstate.State) []zonelayerstate.Character {
	var monsters []zonelayerstate.Character
	for _, id := range layer.CharacterIDs() {
		if c, _ := layer.CharacterByID(id); c.Species().IsMonster() {
			monsters = append(monsters, c)
		}
	}
	return monsters
}

func TestASpawnerFillsItsAreaWithMonstersOfOneGroupAndTheyGoAfterAPerson(t *testing.T) {
	spawn := state.Vec{X: 800, Y: 800}
	c := testkit.Make(t, testkit.Options(t, 7), nil, testkit.ZoneSpec{
		Tiles:  tilemaptest.New(t, 100, 100, spawn, nil),
		Layers: []testkit.LayerSpec{{Capacity: 100}},
		TickMs: 50,
		Spawners: []state.SpawnerPlace{{
			Species: state.SpeciesRabbit, Center: state.Vec{X: 900, Y: 800}, Radius: 100,
		}},
	})
	testkit.Steps(t, c, 12)
	layer := c.ZoneLayer(testkit.Layer1).State()

	monsters := monstersOf(layer)
	if len(monsters) != 3 {
		t.Fatalf("the zonelayer has %d monsters, want the 3 that the spawner has", len(monsters))
	}
	group := monsters[0].Group()
	rabbitSkills := state.Skills{state.Skill{ID: action.NormalAttackSkillID}}
	for _, m := range monsters {
		if m.Stats() != (state.CharacterStats{
			MaxHealth: 1000, PhysicalAttack: 600, CriticalDamageBasisPoints: 10_000,
			WalkSpeedPerSecond: 120, RunSpeedBonusPerSecond: 20, SightUnits: 512,
			Radius: 16,
		}) ||
			!reflect.DeepEqual(m.Skills(), rabbitSkills) {
			t.Fatalf("a rabbit has the stats %+v and the skills %+v, want the configuration's",
				m.Stats(), m.Skills())
		}
		body, _ := layer.CharacterEntityByCharacterID(m.CharacterID())
		at, home := body.Position(), m.Auto().Home
		// it was made in the area of the spawner, which is its home, and walks about its home
		if m.Species() != state.SpeciesRabbit || m.Group() != group || group.ID == 0 ||
			!m.Auto().Enabled || m.PlayerID() != 0 ||
			home.X < 800 || home.X > 1000 || home.Y < 700 || home.Y > 900 ||
			math.Hypot(float64(at.X-home.X), float64(at.Y-home.Y)) > 192+16 {
			t.Fatalf("a monster is %+v at %v", m, at)
		}
	}
	spawner, _ := layer.SpawnerByID(1)
	if spawner.Alive() != 3 || spawner.Pending() != 0 || spawner.Missing() != 0 {
		t.Fatalf("the spawner counts %d alive, %d on the way", spawner.Alive(), spawner.Pending())
	}

	// a person comes in at the spawn point, in no group, and the rabbits go after it
	testkit.EnterPlayers(
		t, c, command.WorldPlayerCharacterCreateCommand{
			PlayerID: 1, Name: "person", LookID: 1, StartZone: 1,
		},
	)
	testkit.Steps(t, c, 100)
	var person zonelayerstate.Character
	for _, id := range layer.CharacterIDs() {
		if p, _ := layer.CharacterByID(id); p.PlayerID() == 1 {
			person = p
		}
	}
	personSkills := state.Skills{state.Skill{ID: action.NormalAttackSkillID}}
	if person.Stats() != (state.CharacterStats{
		MaxHealth: 10_000, PhysicalAttack: 100, CriticalDamageBasisPoints: 10_000,
		WalkSpeedPerSecond: 3,
		SightUnits:         1024, Radius: 12, RunSpeedBonusPerSecond: 40, MaxStamina: 10_000,
	}) ||
		!reflect.DeepEqual(person.Skills(), personSkills) {
		t.Fatalf("a person has the stats %+v and the skills %+v, want what the configuration says",
			person.Stats(), person.Skills())
	}
	if person.CharacterID() == 0 || person.Health() >= 10_000 {
		t.Fatalf("the person has %d health after 100 ticks, want less", person.Health())
	}
}

func TestASpawnerAddedToTheZoneAfterTheLayersExistReachesEveryLayerOnce(t *testing.T) {
	spawn := state.Vec{X: 800, Y: 800}
	c := testkit.Make(t, testkit.Options(t, 7), nil, testkit.ZoneSpec{
		Tiles:  tilemaptest.New(t, 100, 100, spawn, nil),
		Layers: []testkit.LayerSpec{{Capacity: 100}, {Capacity: 100}},
		TickMs: 50,
	})
	testkit.Steps(t, c, 5)
	if !c.World.SendCommand(command.WorldZoneSpawnerAddCommand{
		ZoneID: testkit.Zone1,
		Place: state.SpawnerPlace{
			Species: state.SpeciesRabbit, Center: state.Vec{X: 900, Y: 800}, Radius: 100,
		},
	}) {
		t.Fatal("the queue of the world is full")
	}
	testkit.Steps(t, c, 30)
	for _, id := range []sim.StateID{testkit.Layer1, testkit.Layer2} {
		layer := c.ZoneLayer(id).State()
		if got := len(monstersOf(layer)); got != 3 {
			t.Fatalf("the layer %v has %d monsters, want the 3 of one spawner", id, got)
		}
		if _, ok := layer.SpawnerByID(1); !ok {
			t.Fatalf("the layer %v has no spawner of the zone", id)
		}
	}
}

func TestASpawnerOfTheZoneThatCameBeforeTheLayersGivesEachLayerItsOwnMonsters(t *testing.T) {
	spawn := state.Vec{X: 800, Y: 800}
	c := testkit.Make(t, testkit.Options(t, 7), nil, testkit.ZoneSpec{
		Tiles:  tilemaptest.New(t, 100, 100, spawn, nil),
		Layers: []testkit.LayerSpec{{Capacity: 100}, {Capacity: 100}},
		TickMs: 50,
		Spawners: []state.SpawnerPlace{{
			Species: state.SpeciesRabbit, Center: state.Vec{X: 900, Y: 800}, Radius: 100,
		}},
	})
	testkit.Steps(t, c, 30)
	for _, id := range []sim.StateID{testkit.Layer1, testkit.Layer2} {
		if got := len(monstersOf(c.ZoneLayer(id).State())); got != 3 {
			t.Fatalf("the layer %v has %d monsters, want 3", id, got)
		}
	}
}
