package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

const (
	hitPig      = state.CharacterID(1)
	hitAttacker = state.CharacterID(2)
	// hitsToStudent is monster.pig.piglet.transform.hits_taken of the configuration of the tests
	hitsToStudent = 3
)

var (
	hitPigAt      = state.Vec{X: 800, Y: 800}
	hitAttackerAt = state.Vec{X: 700, Y: 800}
)

// aPiglet is a piglet that nothing hurts and that runs from whoever hits it, at hitPigAt.
func aPiglet() zonelayerstate.Character {
	template := aPigletTemplate()
	character, err := zonelayerstate.NewCharacterOfTemplate(hitPig, template, state.Group{}, 1)
	if err != nil {
		panic(err)
	}
	character.SetAutoHome(hitPigAt)
	return character
}

// aPigletTemplate is what the piglet of the tests is made from.
func aPigletTemplate() state.CharacterTemplate {
	return state.CharacterTemplate{
		Species: state.SpeciesPig, Form: 0, Name: "piglet",
		Stats: state.CharacterStats{
			MaxHealth: 1_000_000, PhysicalDefense: 1_000_000, WalkSpeedPerSecond: 90,
			RunSpeedBonusPerSecond: 100,
			Radius:                 24, SightUnits: 256,
		},
		Auto: state.AutoMode{
			Enabled: true, PatrolRange: 1200, PatrolMovePercent: 10, PatrolMaxDistance: 300,
			ActivityRange: 32_000, ReactionTicks: 4,
			HitReaction: state.HitReactionFlee, AlarmTicks: 60, RunWhen: state.RunThreatened,
			ThreatRange: 100, FleeMinDistance: 200,
		},
	}
}

// aPigWorld is a zonelayer with a piglet and a person who hits it, on an open map.
func aPigWorld(t *testing.T) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(aPiglet(), hitPigAt)
	attacker := newCharacter(hitAttacker, "person", 100, 200, 24)
	zoneLayerState.AddCharacterEntity(attacker, hitAttackerAt)
	tiles := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	registry := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	return zoneLayerState, registry
}

// hitThePig runs a hit of the person on the pig, and what follows it, at the tick.
func hitThePig(
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
) {
	plan := sim.NewPlan[*zonelayerstate.State]()
	context := &sim.Context{Tick: tick, Self: 1, Rand: newRandom(tick)}
	plan.Append(action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: hitAttacker, TargetCharacterID: hitPig, Kind: action.PhysicalDamage,
		DamageScaleBasisPoints: state.BasisPointsPerWhole,
	})
	for {
		entry, more := plan.Next(8)
		if !more {
			return
		}
		entry.Action().Apply(context, zoneLayerState, registry, plan)
	}
}

func TestAHitThatDoesNoDamageIsCountedAndTheKthOneMakesAStudentWhereThePigStands(t *testing.T) {
	zoneLayerState, registry := aPigWorld(t)
	for hit := 1; hit < hitsToStudent; hit++ {
		hitThePig(zoneLayerState, registry, uint64(10*hit))
		pig, _ := zoneLayerState.CharacterByID(hitPig)
		if pig.FormID() != 0 || pig.HitsTaken() != uint32(hit) || pig.Health() != 1_000_000 {
			t.Fatalf("after %d hits the pig is form %d, has %d hits and %d health",
				hit, pig.FormID(), pig.HitsTaken(), pig.Health())
		}
	}
	hitThePig(zoneLayerState, registry, 100)
	pig, _ := zoneLayerState.CharacterByID(hitPig)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(hitPig)
	if pig.FormID() != 1 || pig.HitsTaken() != 0 {
		t.Fatalf("after the last hit the pig is form %d with %d hits, want the student and none",
			pig.FormID(), pig.HitsTaken())
	}
	speed := pig.Stats().WalkSpeedPerSecond
	if body.Position() != hitPigAt || speed == 90 || pig.Species() != state.SpeciesPig {
		t.Fatalf("the student is at %v with a speed of %d", body.Position(), speed)
	}
	if pig.Auto().Home != hitPigAt || len(pig.Skills()) != 0 {
		t.Fatalf("the student has the home %v and the skills %v", pig.Auto().Home, pig.Skills())
	}
}

func TestAStudentThatIsHitStaysAStudentAndRunsFromWhoeverHitIt(t *testing.T) {
	zoneLayerState, registry := aPigWorld(t)
	for hit := range 3 * hitsToStudent {
		hitThePig(zoneLayerState, registry, uint64(10+hit))
	}
	pig, _ := zoneLayerState.CharacterByID(hitPig)
	if pig.FormID() != 1 || pig.Auto().FleeFrom != hitAttackerAt || pig.Auto().AlarmUntilTick == 0 {
		t.Fatalf("the pig is form %d and flees from %v until %d",
			pig.FormID(), pig.Auto().FleeFrom, pig.Auto().AlarmUntilTick)
	}
}

func TestAPigThatIsHitRunsFarFromWhoeverHitItAndNeverHasAFocusNorUsesASkill(t *testing.T) {
	zoneLayerState, registry := aPigWorld(t)
	hitThePig(zoneLayerState, registry, 10)
	registry.TakeSelf()
	plan := sim.NewPlan[*zonelayerstate.State]()
	(action.ZoneLayerCharacterAutoModeRunAction{CharacterID: hitPig}).Apply(
		&sim.Context{Tick: 11, Self: 1, Rand: newRandom(11)}, zoneLayerState, registry, plan,
	)
	var moves []action.ZoneLayerCharacterMoveToAction
	for _, scheduled := range registry.TakeSelf() {
		if move, ok := scheduled.Action.(action.ZoneLayerCharacterMoveToAction); ok {
			moves = append(moves, move)
		}
	}
	if len(moves) != 1 {
		t.Fatalf("the pig set %d moves, want one away from the person", len(moves))
	}
	points := moves[0].Walk.Points()
	end := points[len(points)-1]
	if distance(end, hitAttackerAt) <= distance(hitPigAt, hitAttackerAt) {
		t.Fatalf("the pig runs to %v, no farther from the person at %v than where it was",
			end, hitAttackerAt)
	}
	pig, _ := zoneLayerState.CharacterByID(hitPig)
	if pig.Auto().Focus != 0 {
		t.Fatalf("the pig has the focus %d", pig.Auto().Focus)
	}
	if pig.Gait() != state.GaitRun || end.X <= hitPigAt.X {
		t.Fatalf("the pig goes in the gait %d to %v, want the run, away from the person",
			pig.Gait(), end)
	}
}

// reactOnce runs the auto mode of the pig once, at the tick.
func reactOnce(
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
) {
	(action.ZoneLayerCharacterAutoModeRunAction{CharacterID: hitPig}).Apply(
		&sim.Context{Tick: tick, Self: 1, Rand: newRandom(tick)}, zoneLayerState, registry,
		sim.NewPlan[*zonelayerstate.State](),
	)
}

func TestAPigWalksUntilAPersonIsWithinTheThreatRangeAndRunsAwayFromThePerson(t *testing.T) {
	zoneLayerState, registry := aPigWorld(t)
	zoneLayerState.MoveEntityAlong(2, []state.Vec{{X: 300, Y: 800}}, 0)
	pig, _ := zoneLayerState.CharacterByID(hitPig)
	reactOnce(zoneLayerState, registry, 11)
	if pig, _ = zoneLayerState.CharacterByID(hitPig); pig.Gait() != state.GaitWalk {
		t.Fatalf("the pig with no person near goes in the gait %d, want the walk", pig.Gait())
	}

	zoneLayerState.MoveEntityAlong(2, []state.Vec{hitAttackerAt}, 0)
	reactOnce(zoneLayerState, registry, 12)
	if pig, _ = zoneLayerState.CharacterByID(hitPig); pig.Gait() != state.GaitRun {
		t.Fatalf("the pig with a person at 100 units goes in the gait %d, want the run", pig.Gait())
	}

	zoneLayerState.MoveEntityAlong(2, []state.Vec{{X: 300, Y: 800}}, 0)
	reactOnce(zoneLayerState, registry, 13)
	if pig, _ = zoneLayerState.CharacterByID(hitPig); pig.Gait() != state.GaitRun {
		t.Fatalf("after the person left the pig goes in the gait %d, want the run on", pig.Gait())
	}
	reactOnce(zoneLayerState, registry, 200)
	if pig, _ = zoneLayerState.CharacterByID(hitPig); pig.Gait() != state.GaitWalk {
		t.Fatalf("long after the person the pig goes in the gait %d, want the walk", pig.Gait())
	}
}

func TestAHitThatIsTheLastOfAPigDoesNotCountNorMoveIt(t *testing.T) {
	zoneLayerState, registry := aPigWorld(t)
	plan := sim.NewPlan[*zonelayerstate.State]()
	(action.ZoneLayerCharacterHitTakenAction{
		TargetCharacterID: 7, AttackerCharacterID: hitAttacker,
	}).Apply(&sim.Context{Tick: 10, Self: 1, Rand: newRandom(10)}, zoneLayerState, registry, plan)
	pig, _ := zoneLayerState.CharacterByID(hitPig)
	if pig.HitsTaken() != 0 || len(registry.TakeSelf()) != 0 {
		t.Fatalf("a hit on a character that is not there changed the pig: %d hits", pig.HitsTaken())
	}
}

func TestAPigThatBecomesAStudentIsStillTheOneMonsterOfItsSpawner(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddSpawner(entity.NewSpawnerEntity(
		1, state.SpawnerSpec{Center: hitPigAt, Radius: 100, MaxAlive: 1}, aPigletTemplate(),
		state.Group{},
	))
	zoneLayerState.AddCharacterEntity(aPiglet(), hitPigAt)
	zoneLayerState.AddCharacterEntity(
		newCharacter(hitAttacker, "person", 100, 200, 24), hitAttackerAt,
	)
	tiles := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	registry := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	for hit := range hitsToStudent {
		hitThePig(zoneLayerState, registry, uint64(10+hit))
	}
	spawner, _ := zoneLayerState.SpawnerByID(1)
	if pig, _ := zoneLayerState.CharacterByID(hitPig); pig.FormID() != 1 ||
		spawner.Alive() != 1 || spawner.Missing() != 0 {
		t.Fatalf("form %d, the spawner has %d alive and lacks %d",
			pig.FormID(), spawner.Alive(), spawner.Missing())
	}
}

// movesSetBy runs the auto mode of the pig once, at the tick, and says the moves that it set.
func movesSetBy(
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
) int {
	registry.TakeSelf()
	reactOnce(zoneLayerState, registry, tick)
	moves := 0
	for _, scheduled := range registry.TakeSelf() {
		if _, ok := scheduled.Action.(action.ZoneLayerCharacterMoveToAction); ok {
			moves++
		}
	}
	return moves
}

func TestAPigPlansItsFlightAgainAtEachReactionSoItNeverStopsBetweenTwoFlights(t *testing.T) {
	zoneLayerState, registry := aPigWorld(t)
	hitThePig(zoneLayerState, registry, 10)
	if moves := movesSetBy(zoneLayerState, registry, 11); moves != 1 {
		t.Fatalf("the pig that was hit set %d moves, want the flight", moves)
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(hitPig)
	zoneLayerState.StartCharacterActivity(hitPig, action.WalkActivity{}, body.Position())
	for tick := uint64(12); tick < 40; tick += 4 {
		if moves := movesSetBy(zoneLayerState, registry, tick); moves != 1 {
			t.Fatalf("at tick %d the pig set %d moves while it runs away, want 1: a flight that "+
				"ends between two reactions leaves the pig standing until the next", tick, moves)
		}
	}
}

func TestAPigThatWalksAboutKeepsItsWalkAndPlansANewOneWhenItStops(t *testing.T) {
	zoneLayerState, registry := aPigWorld(t)
	zoneLayerState.MoveEntityAlong(2, []state.Vec{{X: 300, Y: 800}}, 0)
	planned := 0
	for tick := uint64(11); tick < 411; tick += 4 {
		planned += movesSetBy(zoneLayerState, registry, tick)
	}
	if planned == 0 {
		t.Fatal("the pig that stands never walked about")
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(hitPig)
	zoneLayerState.StartCharacterActivity(hitPig, action.WalkActivity{}, body.Position())
	for tick := uint64(411); tick < 811; tick += 4 {
		if moves := movesSetBy(zoneLayerState, registry, tick); moves != 0 {
			t.Fatalf("at tick %d the pig planned a walk while it walks", tick)
		}
	}
}
