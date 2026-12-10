package action_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// the sums of the kinds of target that the tests choose
const (
	anyPeople         = state.TargetOtherGroupPlayers | state.TargetOwnGroupPlayers
	monstersAndOthers = state.TargetMonsters | state.TargetOtherGroupPlayers
	monstersAndOwn    = state.TargetMonsters | state.TargetOwnGroupPlayers
	anyTarget         = state.TargetMonsters | anyPeople
)

const (
	autoReaction = 20
	autoMonster  = state.CharacterID(1)
	autoPlayer   = state.CharacterID(2)
)

// aRabbitInAuto is a monster in auto mode with its home where it enters.
func aRabbitInAuto(group state.Group, targets state.AutoTargetKinds) zonelayerstate.Character {
	template := state.CharacterTemplate{
		Species: state.SpeciesRabbit, Name: "rabbit",
		Stats: state.CharacterStats{
			MaxHealth: 10, PhysicalAttack: 6, WalkSpeedPerSecond: 120, Radius: 16, SightUnits: 512,
		},
		Skills:      state.Skills{state.Skill{ID: action.NormalAttackSkillID}},
		CorpseTicks: 100,
		Auto: state.AutoMode{
			Enabled: true, PatrolRange: 192, PatrolMovePercent: 50, PatrolMaxDistance: 120,
			ActivityRange: 512, EngageRange: 256, ChaseRange: 384,
			TargetKinds: targets, ReactionTicks: autoReaction,
		},
	}
	character, err := zonelayerstate.NewCharacterOfTemplate(autoMonster, template, group, 1)
	if err != nil {
		panic(err)
	}
	return character
}

// anAutoWorld is a zonelayer of 50 ticks a second on an open map of 100 by 100 cells, with a rabbit
// at (800, 800) and a person at the position, in its group, and the registry that an action of it
// is run with.
func anAutoWorld(
	t *testing.T, rabbitGroup state.Group, targets state.AutoTargetKinds, person state.Vec,
	personGroup state.Group,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	rabbit := aRabbitInAuto(rabbitGroup, targets)
	rabbit.SetAutoHome(state.Vec{X: 800, Y: 800})
	zoneLayerState.AddCharacterEntity(rabbit, state.Vec{X: 800, Y: 800})
	other := newCharacter(autoPlayer, "person", 100, 200, 24)
	other.SetGroup(personGroup)
	zoneLayerState.AddCharacterEntity(other, person)
	tiles := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	return zoneLayerState, reg
}

// runAuto runs the auto action of the rabbit at a tick, and returns the plan it was given and the
// moves that it set for the next tick.
func runAuto(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
) (*sim.Plan[*zonelayerstate.State], []action.ZoneLayerCharacterMoveToAction) {
	plan := sim.NewPlan[*zonelayerstate.State]()
	random := rand.New(rand.NewPCG(tick, 7))
	(action.ZoneLayerCharacterAutoModeRunAction{CharacterID: autoMonster}).Apply(
		&sim.Context{Tick: tick, Self: 1, Rand: random}, zoneLayerState, reg, plan,
	)
	var moves []action.ZoneLayerCharacterMoveToAction
	for _, scheduled := range reg.TakeSelf() {
		if move, ok := scheduled.Action.(action.ZoneLayerCharacterMoveToAction); ok {
			moves = append(moves, move)
		}
	}
	return plan, moves
}

func focusOf(zoneLayerState *zonelayerstate.State) state.CharacterID {
	character, _ := zoneLayerState.CharacterByID(autoMonster)
	return character.Auto().Focus
}

func distance(first, vec state.Vec) float64 {
	return math.Hypot(float64(first.X-vec.X), float64(first.Y-vec.Y))
}

func TestAnAutoCharacterGoesAfterTheNearestTargetWithinItsEngageRange(t *testing.T) {
	zoneLayerState, reg := anAutoWorld(
		t, state.Group{ID: 3}, anyPeople, state.Vec{X: 960, Y: 800}, state.Group{},
	)
	_, moves := runAuto(zoneLayerState, reg, 100)
	if focusOf(zoneLayerState) != autoPlayer {
		t.Fatalf("the focus is %d, want the person", focusOf(zoneLayerState))
	}
	if len(moves) != 1 {
		t.Fatalf("the rabbit set %d moves, want one toward the person", len(moves))
	}
	points := moves[0].Walk.Points()
	if end := points[len(points)-1]; distance(end, state.Vec{X: 960, Y: 800}) > 64 {
		t.Fatalf("the walk ends at %v, farther from the person than the reach of the attack", end)
	}
}

func TestAnAutoCharacterDoesNotGoAfterWhatItDoesNotTarget(t *testing.T) {
	someone := state.Vec{X: 960, Y: 800}
	for name, testCase := range map[string]struct {
		targets      state.AutoTargetKinds
		person       state.Vec
		personsGroup state.Group
	}{
		"people are not chosen": {state.TargetMonsters, someone, state.Group{}},
		"a person of its group": {
			state.TargetOtherGroupPlayers, someone, state.Group{ID: 3},
		},
		"out of the engage range": {anyPeople, state.Vec{X: 1200, Y: 800}, state.Group{}},
	} {
		zoneLayerState, reg := anAutoWorld(
			t, state.Group{ID: 3}, testCase.targets, testCase.person, testCase.personsGroup,
		)
		runAuto(zoneLayerState, reg, 100)
		if focusOf(zoneLayerState) != 0 {
			t.Errorf("%s: the rabbit goes after %d", name, focusOf(zoneLayerState))
		}
	}
}

func TestAnAutoCharacterOfAnotherGroupGoesAfterAPersonInNoGroupAndOneInAnotherGroup(t *testing.T) {
	someone := state.Vec{X: 960, Y: 800}
	targets := state.TargetOtherGroupPlayers
	for name, group := range map[string]state.Group{"none": {}, "another": {ID: 4}} {
		zoneLayerState, reg := anAutoWorld(t, state.Group{ID: 3}, targets, someone, group)
		runAuto(zoneLayerState, reg, 100)
		if focusOf(zoneLayerState) != autoPlayer {
			t.Errorf("a person of the group %s is not gone after", name)
		}
	}
}

func TestAnAutoCharacterHitsATargetInReachInsteadOfMoving(t *testing.T) {
	zoneLayerState, reg := anAutoWorld(
		t, state.Group{ID: 3}, anyPeople, state.Vec{X: 840, Y: 800}, state.Group{},
	)
	plan, moves := runAuto(zoneLayerState, reg, 100)
	if len(moves) != 0 {
		t.Fatalf("a rabbit that is within reach moves: %v", moves)
	}
	hits := 0
	for range plan.FindByID[action.ZoneLayerCharacterSkillCastAction](
		action.ZoneLayerCharacterSkillCastActionID,
	) {
		hits++
	}
	if hits != 1 {
		t.Fatalf("a rabbit that is within reach hits %d times, want once", hits)
	}
}

func TestAnAutoCharacterLetsGoATargetOutOfItsChaseRangeAndGoesBackToItsPatrolRange(t *testing.T) {
	zoneLayerState, reg := anAutoWorld(
		t, state.Group{ID: 3}, anyPeople, state.Vec{X: 960, Y: 800}, state.Group{},
	)
	runAuto(zoneLayerState, reg, 100)
	if focusOf(zoneLayerState) != autoPlayer {
		t.Fatal("the rabbit did not go after the person")
	}
	// the person goes out of the chase range, and the rabbit is out of its patrol range
	person, _ := zoneLayerState.CharacterEntityByCharacterID(autoPlayer)
	zoneLayerState.MoveEntityAlong(person.ID(), []state.Vec{{X: 1500, Y: 800}}, 0)
	rabbit, _ := zoneLayerState.CharacterEntityByCharacterID(autoMonster)
	zoneLayerState.MoveEntityAlong(rabbit.ID(), []state.Vec{{X: 1100, Y: 800}}, 0)
	_, moves := runAuto(zoneLayerState, reg, 120)
	if focusOf(zoneLayerState) != 0 {
		t.Fatalf("the rabbit still goes after %d", focusOf(zoneLayerState))
	}
	if len(moves) != 1 {
		t.Fatalf("the rabbit set %d moves, want one back toward its home", len(moves))
	}
	points := moves[0].Walk.Points()
	if end := points[len(points)-1]; distance(end, state.Vec{X: 800, Y: 800}) >= 192 {
		t.Fatalf("the walk back ends at %v, out of the patrol range", end)
	}
}

func TestAnAutoCharacterThatIsDeadSetsNothingAgain(t *testing.T) {
	zoneLayerState, reg := anAutoWorld(
		t, state.Group{ID: 3}, anyPeople, state.Vec{X: 960, Y: 800}, state.Group{},
	)
	rabbit, _ := zoneLayerState.CharacterEntityByCharacterID(autoMonster)
	zoneLayerState.DamageEntity(rabbit.ID(), 100, 0)
	runAuto(zoneLayerState, reg, 100)
	if again := reg.TakeSelf(); len(again) != 0 {
		t.Fatalf("a dead rabbit set %d actions", len(again))
	}
}

func TestAnAutoCharacterThatHasNoTargetWalksAboutNotFartherThanItGoesInOneReaction(t *testing.T) {
	zoneLayerState, reg := anAutoWorld(
		t, state.Group{ID: 3}, anyPeople, state.Vec{X: 1500, Y: 1500}, state.Group{},
	)
	home := state.Vec{X: 800, Y: 800}
	moved := 0
	for tick := uint64(100); tick < 100+40*autoReaction; tick += autoReaction {
		rabbit, _ := zoneLayerState.CharacterEntityByCharacterID(autoMonster)
		_, moves := runAuto(zoneLayerState, reg, tick)
		for _, move := range moves {
			moved++
			points := move.Walk.Points()
			end := points[len(points)-1]
			if distance(rabbit.Position(), end) > 6*autoReaction+16 {
				t.Fatalf("a walk to %v from %v is farther than a reaction", end, rabbit.Position())
			}
			if distance(home, end) > 192 {
				t.Fatalf("the rabbit walks to %v, out of its patrol range", end)
			}
			zoneLayerState.MoveEntityAlong(rabbit.ID(), []state.Vec{end}, 0)
		}
	}
	if moved < 8 || moved > 32 {
		t.Fatalf("the rabbit walked %d times in 40 reactions, want about half of them", moved)
	}
}

func TestAnAutoCharacterOutOfItsPatrolRangeGoesAfterAnotherTargetBeforeItGoesBack(t *testing.T) {
	zoneLayerState, reg := anAutoWorld(
		t, state.Group{ID: 3}, anyPeople, state.Vec{X: 960, Y: 800}, state.Group{},
	)
	rabbit, _ := zoneLayerState.CharacterByID(autoMonster)
	auto := rabbit.Auto()
	auto.Home = state.Vec{X: 500, Y: 800} // the rabbit is 300 units from it, past its patrol range
	zoneLayerState.SetAutoMode(autoMonster, auto)

	runAuto(zoneLayerState, reg, 100)

	if focusOf(zoneLayerState) != autoPlayer {
		t.Fatalf("the focus is %d, want the person within the activity range",
			focusOf(zoneLayerState))
	}
}
