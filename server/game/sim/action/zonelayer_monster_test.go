package action_test

import (
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aSpawnerWorld is a zonelayer of 50 ticks a second on an open map, with a spawner of rabbits (3 at
// most, every 5 ticks, within 100 units of (800, 800)) and the registry that its actions run with.
func aSpawnerWorld(
	t *testing.T,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	tiles := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	zoneLayerState.PrepareOccupancy(100, 100)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	template := aRabbitInAuto(state.Group{ID: 3, ShareSight: true}, anyPeople)
	spec := state.SpawnerSpec{
		Species: state.SpeciesRabbit, Center: state.Vec{X: 800, Y: 800}, Radius: 100,
		MaxAlive: 3, RefillEveryTicks: 5,
	}
	zoneLayerState.AddSpawner(entity.NewSpawnerEntity(1, spec, state.CharacterTemplate{
		Species: state.SpeciesRabbit, Name: "rabbit",
		Stats: state.CharacterStats{
			MaxHealth: 10, PhysicalAttack: 6, WalkSpeedPerSecond: 120, Radius: 16, SightUnits: 512,
		},
		CorpseTicks: 100, Auto: template.Auto(),
	}, state.Group{ID: 3, ShareSight: true}))
	return zoneLayerState, reg
}

func runSpawn(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
	fill bool,
) []action.WorldCharacterCreateAction {
	random := newRandom(tick)
	(action.ZoneLayerSpawnerSpawnAction{SpawnerID: 1, Fill: fill}).Apply(
		&sim.Context{Tick: tick, Self: 1, Rand: random}, zoneLayerState, reg,
		sim.NewPlan[*zonelayerstate.State](),
	)
	var asked []action.WorldCharacterCreateAction
	for _, message := range reg.Take() {
		sent := message.(*sim.ActionMessage[*worldstate.State])
		if _, ok := sent.OnFail().(onfail.Drop); !ok {
			panic("a request for a monster has no Drop")
		}
		asked = append(asked, sent.Actions[0].(action.WorldCharacterCreateAction))
	}
	return asked
}

func TestASpawnerAsksForAllThatItLacksThenForOneAtATimeNeverBeyondItsMost(t *testing.T) {
	zoneLayerState, reg := aSpawnerWorld(t)
	first := runSpawn(zoneLayerState, reg, 10, true)
	if len(first) != 3 {
		t.Fatalf("the spawner asked for %d monsters at first, want 3", len(first))
	}
	for _, ask := range first {
		distanceUnits := distance(ask.At, state.Vec{X: 800, Y: 800})
		if ask.Group != 3 || ask.SpawnerID != 1 || ask.ZoneLayerID != 1 || distanceUnits > 100 ||
			ask.Template.Species != state.SpeciesRabbit {
			t.Fatalf("a request is %+v", ask)
		}
	}
	if again := runSpawn(zoneLayerState, reg, 15, false); len(again) != 0 {
		t.Fatalf("the spawner asked for %d more while 3 are on their way", len(again))
	}
	// none came, and what was asked is let go of after a while: it asks again, one at a time
	if later := runSpawn(zoneLayerState, reg, 400, false); len(later) != 1 {
		t.Fatalf("the spawner asked for %d after what it asked was lost, want one", len(later))
	}
}

func TestAMonsterThatDiesIsReplacedByACorpseTheNextTickThatIsRemovedLaterAndTheSpawnerCountsIt(
	t *testing.T,
) {
	zoneLayerState, reg := aSpawnerWorld(t)
	runSpawn(zoneLayerState, reg, 10, true)
	reg.TakeSelf() // the next turn of the spawner
	rabbit := aRabbitInAuto(state.Group{ID: 3, ShareSight: true}, anyPeople)
	zoneLayerState.AddCharacterEntity(rabbit, state.Vec{X: 800, Y: 800})
	spawner, _ := zoneLayerState.SpawnerByID(1)
	if spawner.Alive() != 1 || spawner.Pending() != 2 {
		t.Fatalf("the spawner counts %d alive and %d on the way, want 1 and 2",
			spawner.Alive(), spawner.Pending())
	}

	zoneLayerState.AddCharacterEntity(aKiller(), state.Vec{X: 820, Y: 800})
	plan := sim.NewPlan[*zonelayerstate.State]()
	(action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: killerID, TargetCharacterID: autoMonster, Kind: action.PhysicalDamage,
		DamageScaleBasisPoints: 10_000,
	}).Apply(&sim.Context{Tick: 50}, zoneLayerState, reg, plan)
	// the plan holds the reward of the killer, and no loot yet
	if _, held := zoneLayerState.CharacterByID(autoMonster); !held || plan.Len() != 1 {
		t.Fatal("a monster that died left, or dropped its loot, in the tick that it died")
	}
	if len(zoneLayerState.EntityIDsOfKind(state.RabbitCorpseKindID)) != 0 {
		t.Fatal("a monster that died left a corpse in the tick that it died")
	}
	laying := reg.TakeSelf()
	want := action.ZoneLayerCharacterCorpseLayAction{CharacterID: autoMonster}
	if len(laying) != 1 || laying[0].At != 51 || laying[0].Action != want {
		t.Fatalf("what was set for later is %+v, want the corpse laid at 51", laying)
	}
	laying[0].Action.Apply(&sim.Context{Tick: 51}, zoneLayerState, reg, plan)
	if _, held := zoneLayerState.CharacterByID(autoMonster); held {
		t.Fatal("a monster that died is still a character of the zonelayer the next tick")
	}
	reward, planned := plan.Next(8)
	if want := (action.ZoneLayerCharacterKillRewardGrantAction{
		KillerCharacterID: killerID, SpiritualQi: 300, Experience: 10,
	}); !planned || reward.Action() != want {
		t.Fatalf("what comes first in the tick is %+v, want the reward of the killer", reward)
	}
	loot, planned := plan.Next(8)
	if want := (action.ZoneLayerCharacterLootDropAction{
		Species: state.SpeciesRabbit, At: state.Vec{X: 800, Y: 800},
	}); !planned || loot.Action() != want {
		t.Fatalf("what comes next in the tick is %+v, want its loot dropped where it died", loot)
	}
	corpses := zoneLayerState.EntityIDsOfKind(state.RabbitCorpseKindID)
	if len(corpses) != 1 {
		t.Fatalf("the zonelayer has %d corpses of a rabbit, want one", len(corpses))
	}
	spawner, _ = zoneLayerState.SpawnerByID(1)
	if spawner.Alive() != 0 {
		t.Fatalf("the spawner counts %d alive after the rabbit died, want none", spawner.Alive())
	}
	scheduled := reg.TakeSelf()
	if len(scheduled) != 1 || scheduled[0].At != 151 {
		t.Fatalf("what was set for later is %+v, want the corpse removed at 151", scheduled)
	}
	scheduled[0].Action.Apply(
		&sim.Context{Tick: 151}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	if len(zoneLayerState.EntityIDsOfKind(state.RabbitCorpseKindID)) != 0 {
		t.Fatal("the corpse is still on the ground after its time")
	}
}

func TestAMonsterThatIsHitAgainInTheTickThatItDiedIsLaidOnce(t *testing.T) {
	zoneLayerState, reg := aSpawnerWorld(t)
	rabbit := aRabbitInAuto(state.Group{ID: 3, ShareSight: true}, anyPeople)
	zoneLayerState.AddCharacterEntity(rabbit, state.Vec{X: 800, Y: 800})
	zoneLayerState.AddCharacterEntity(aKiller(), state.Vec{X: 820, Y: 800})
	reg.TakeSelf()
	hit := action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: killerID, TargetCharacterID: autoMonster, Kind: action.PhysicalDamage,
		DamageScaleBasisPoints: 10_000,
	}
	for range 2 {
		hit.Apply(&sim.Context{Tick: 50}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State]())
	}
	if laying := reg.TakeSelf(); len(laying) != 1 {
		t.Fatalf("two hits in the tick that it died set %d actions for later, want one",
			len(laying))
	}
}

func TestAPersonThatDiesLeavesNoCorpseAndStaysWhereItIs(t *testing.T) {
	zoneLayerState, reg := anAutoWorld(
		t, state.Group{ID: 3}, anyPeople, state.Vec{X: 960, Y: 800}, state.Group{},
	)
	zoneLayerState.AddCharacterEntity(aKiller(), state.Vec{X: 940, Y: 800})
	kill := action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: killerID, TargetCharacterID: autoPlayer, Kind: action.PhysicalDamage,
		DamageScaleBasisPoints: 10_000,
	}
	plan := sim.NewPlan[*zonelayerstate.State]()
	kill.Apply(&sim.Context{Tick: 50}, zoneLayerState, reg, plan)
	if _, held := zoneLayerState.CharacterByID(autoPlayer); !held {
		t.Fatal("a person that died left the zonelayer")
	}
	if plan.Len() != 1 {
		t.Fatal("a person that died dropped loot, or gave its killer no reward")
	}
	later := reg.TakeSelf()
	if len(zoneLayerState.EntityIDsOfKind(state.RabbitCorpseKindID)) != 0 || len(later) != 2 {
		t.Fatal("a person that died left a corpse, or set more than its respawn and hiding")
	}
	if _, respawns := later[0].Action.(action.ZoneLayerCharacterRespawnAction); !respawns {
		t.Fatalf("a person that died set %T for later, want its respawn", later[0].Action)
	}
	if _, hides := later[1].Action.(action.ZoneLayerCharacterDeadBodyHideAction); !hides {
		t.Fatalf("a person that died set %T for later, want the hiding", later[1].Action)
	}
}

func newRandom(tick uint64) *rand.Rand { return rand.New(rand.NewPCG(tick, 11)) }

// killerID is the character of aKiller.
const killerID = state.CharacterID(99)

// aKiller is a character whose normal attack kills what it hits: an attack of 1,000 that the skill
// deals whole.
func aKiller() zonelayerstate.Character {
	stats := state.CharacterStats{
		MaxHealth: 100, PhysicalAttack: 1000, WalkSpeedPerSecond: 200, Radius: 24,
	}
	character, err := zonelayerstate.NewCharacter(killerID, "killer", stats)
	if err != nil {
		panic(err)
	}
	character.SetSkills(state.Skills{state.Skill{ID: action.NormalAttackSkillID}})
	return character
}
