package action_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aDragonFlightWorld is a zonelayer of ticks of 50 ms with the character 1 at (800, 800), who owns
// dragon flight with the numbers of the test configuration (a range of 400 units that grows to 665
// in 2 s of charge, held at most 3 s, from 42, a radius of 42, 406 units a second, 150 percent, 3 s
// of cooldown, half of it when the charge is broken) and a magic attack of 20, and the characters 2
// to 6, each with a body of radius 24 and 100 health, at the positions given.
func aDragonFlightWorld(t *testing.T) (
	*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State],
) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	dragonFlight, _ := action.NewSkill("dragon_flight")
	zoneLayerState.AddCharacterEntity(
		aFighter(1, state.CharacterStats{MaxHealth: 100, MagicAttack: 20},
			state.Skills{dragonFlight}),
		state.Vec{X: 800, Y: 800},
	)
	for id, at := range map[state.CharacterID]state.Vec{
		2: {X: 900, Y: 800},  // on the line
		3: {X: 1000, Y: 860}, // its body 36 units from the line: within the radius
		4: {X: 1100, Y: 870}, // its body 46 units from the line: out of it
		5: {X: 700, Y: 800},  // behind the caster
		6: {X: 1300, Y: 800}, // its body past the end of the range of a short charge
	} {
		zoneLayerState.AddCharacterEntity(
			aFighter(id, state.CharacterStats{MaxHealth: 100, MagicDefense: 1}, nil), at,
		)
	}
	tiles := tilemaptest.New(t, 200, 100, state.Vec{X: 800, Y: 800}, nil)
	return zoneLayerState, &sim.ActionRegistry[*zonelayerstate.State]{
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
		StartConfig: testkit.ConfigSnapshot(t),
	}
}

// flightAt is a cast of dragon flight by the character 1 toward the point: the press of the key,
// or its release while it charges.
func flightAt(point state.Vec) sim.Action[*zonelayerstate.State] {
	return action.ZoneLayerCharacterDragonFlightTriggerAction{CharacterID: 1, TargetPoint: point}
}

// dragonsOf is the detail of the dragons in the zonelayer, and false when there are none.
func dragonsOf(zoneLayerState *zonelayerstate.State) (action.DragonFlightEntityDetail, bool) {
	for _, id := range zoneLayerState.EntityIDsOfKind(state.SkillEntityKindID) {
		dragons, _ := zoneLayerState.SkillEntityByID(id)
		detail, isDragons := dragons.Detail().(action.DragonFlightEntityDetail)
		return detail, isDragons
	}
	return action.DragonFlightEntityDetail{}, false
}

// flyUntilGone runs what the actions set for the next ticks, from the tick, until nothing is set,
// and returns the tick after the last one that ran.
func flyUntilGone(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
) uint64 {
	for {
		self := reg.TakeSelf()
		if len(self) == 0 {
			return tick
		}
		tick++
		for _, scheduled := range self {
			runTick(zoneLayerState, reg, tick, scheduled.Action)
		}
	}
}

// readyAtOf is the tick that the character 1 can cast the skill again at.
func readyAtOf(zoneLayerState *zonelayerstate.State, skillID state.SkillID) uint64 {
	caster, _ := zoneLayerState.CharacterByID(1)
	skill, _ := caster.SkillByID(skillID)
	return skill.ReadyAtTick
}

// runTicks runs the ticks from `from` to `to`, both included: in each, the actions that byTick
// sets for it and what the actions set for themselves for it, as the engine runs them. It returns
// the events that the ticks told.
func runTicks(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	from, to uint64, byTick map[uint64][]sim.Action[*zonelayerstate.State],
) []sim.Event {
	var events []sim.Event
	var waiting []sim.ScheduledAction[*zonelayerstate.State]
	for tick := from; tick <= to; tick++ {
		reg.Tick = tick
		due := slices.Clone(byTick[tick])
		var later []sim.ScheduledAction[*zonelayerstate.State]
		for _, scheduled := range waiting {
			if scheduled.At <= tick {
				due = append(due, scheduled.Action)
			} else {
				later = append(later, scheduled)
			}
		}
		runTick(zoneLayerState, reg, tick, due...)
		waiting = append(later, reg.TakeSelf()...)
		events = append(events, zoneLayerState.TakeEvents()...)
	}
	return events
}

// healthLost is how much health each of the characters 1 to 6 has lost, by its ID.
func healthLost(zoneLayerState *zonelayerstate.State) map[state.CharacterID]int32 {
	lost := map[state.CharacterID]int32{}
	for id := state.CharacterID(1); id <= 6; id++ {
		character, _ := zoneLayerState.CharacterByID(id)
		if character.Health() < 100 {
			lost[id] = 100 - character.Health()
		}
	}
	return lost
}

func TestDragonFlightHitsEachCharacterThatItPassesOnceWithMagicDamage(t *testing.T) {
	zoneLayerState, reg := aDragonFlightWorld(t)
	cast := action.ZoneLayerCharacterSkillCastAction{
		CharacterID: 1, SkillID: action.DragonFlightSkillID,
		TargetPoint: state.Vec{X: 1200, Y: 800},
	}

	runTick(zoneLayerState, reg, 10, cast)
	charging := len(zoneLayerState.EntityIDsOfKind(state.SkillEntityKindID))
	reg.TakeSelf() // the end of the hold, which the release comes before
	runTick(zoneLayerState, reg, 11, cast)
	if got := len(zoneLayerState.EntityIDsOfKind(state.SkillEntityKindID)); charging != 0 ||
		got != 1 {
		t.Fatalf("%d then %d dragons, want none while it charges and one when it is released",
			charging, got)
	}
	last := flyUntilGone(zoneLayerState, reg, 11)

	// 20 * 150 percent, less the magic defense of 1
	want := map[state.CharacterID]int32{2: 29, 3: 29}
	if got := healthLost(zoneLayerState); len(got) != len(want) || got[2] != 29 || got[3] != 29 {
		t.Fatalf("the health lost is %v, want %v", got, want)
	}
	if got := len(zoneLayerState.EntityIDsOfKind(state.SkillEntityKindID)); got != 0 {
		t.Fatalf("%d dragons are left at the end of the range", got)
	}
	// a charge of 50 ms reaches 406 units; from 42, 364 units at 20 units a tick (406 a second in
	// ticks of 50 ms, rounded): 19 ticks of flight
	if last != 30 {
		t.Fatalf("the dragons were taken out at the tick %d, want 30", last)
	}
	hits := 0
	for _, told := range zoneLayerState.TakeEvents() {
		switch told := told.(type) {
		case zonelayerevent.SkillEntityAppeared:
			if told.Entity.SkillID != action.DragonFlightSkillID {
				t.Fatalf("the dragons are told as a thing of the skill %d", told.Entity.SkillID)
			}
		case zonelayerevent.EntityHealthChanged:
			hits++
			if told.SkillID != action.DragonFlightSkillID {
				t.Fatalf("a hit of the dragon flight is told as one of the skill %d", told.SkillID)
			}
		}
	}
	if hits != 2 {
		t.Fatalf("%d hits were told, want 2", hits)
	}
}

func TestTheRangeOfDragonFlightGrowsEvenlyWithTheChargeAndThenStays(t *testing.T) {
	for _, testCase := range []struct {
		chargedTicks uint64
		want         int32
	}{
		{0, 400}, {20, 532}, {50, 665}, // 0 s, 1 s: 400 + 265 / 2, 2.5 s: grown since 2 s
	} {
		zoneLayerState, reg := aDragonFlightWorld(t)
		byTick := map[uint64][]sim.Action[*zonelayerstate.State]{}
		for _, tick := range []uint64{10, 10 + testCase.chargedTicks} {
			byTick[tick] = append(byTick[tick], flightAt(state.Vec{X: 1200, Y: 800}))
		}
		runTicks(zoneLayerState, reg, 10, 10+testCase.chargedTicks, byTick)
		dragons, sent := dragonsOf(zoneLayerState)
		if !sent || dragons.RangeUnits != testCase.want {
			t.Errorf("after %d ticks of charge the dragons are %+v, %v: want a range of %d",
				testCase.chargedTicks, dragons, sent, testCase.want)
		}
		// the full cooldown of 3 s, 60 ticks, from the release
		if ready := readyAtOf(zoneLayerState, action.DragonFlightSkillID); ready !=
			10+testCase.chargedTicks+60 {
			t.Errorf("after %d ticks of charge the skill is ready at %d", testCase.chargedTicks,
				ready)
		}
	}
}

func TestAReleaseAtTheCasterSendsTheDragonsTheWayThePressWasAimed(t *testing.T) {
	zoneLayerState, reg := aDragonFlightWorld(t)

	runTicks(zoneLayerState, reg, 10, 12, map[uint64][]sim.Action[*zonelayerstate.State]{
		10: {flightAt(state.Vec{X: 800, Y: 1200})},
		12: {flightAt(state.Vec{X: 800, Y: 800})},
	})

	if dragons, sent := dragonsOf(zoneLayerState); !sent ||
		dragons.Toward != (state.Vec{X: 800, Y: 1200}) {
		t.Fatalf("the dragons are %+v, %v: want them sent south, as pressed", dragons, sent)
	}
}

func TestAChargeHeldTooLongBreaksItWithHalfTheCooldown(t *testing.T) {
	for name, testCase := range map[string]struct {
		byTick    map[uint64][]sim.Action[*zonelayerstate.State]
		wantReady uint64
	}{
		// held 3 s, 60 ticks, then half the cooldown
		"a hold too long": {map[uint64][]sim.Action[*zonelayerstate.State]{
			10: {flightAt(state.Vec{X: 1200, Y: 800})},
		}, 100},
	} {
		zoneLayerState, reg := aDragonFlightWorld(t)
		events := runTicks(zoneLayerState, reg, 10, 120, testCase.byTick)

		broken := false
		for _, told := range events {
			if ended, ok := told.(zonelayerevent.ActivityEnded); ok &&
				ended.Kind == action.DragonFlightChargeActivityKindID {
				broken = ended.Reason == state.ActivityBroken
			}
		}
		if _, sent := dragonsOf(zoneLayerState); sent || !broken {
			t.Errorf("%s: the charge broken %v, dragons sent %v", name, broken, sent)
		}
		if ready := readyAtOf(zoneLayerState, action.DragonFlightSkillID); ready !=
			testCase.wantReady {
			t.Errorf("%s: the skill is ready at %d, want %d", name, ready, testCase.wantReady)
		}
	}
}

// walkWest is a walk of the character 1 to the point (500, 800), 300 units west of its place.
func walkWest() sim.Action[*zonelayerstate.State] {
	return action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 500, Y: 800}}),
	}
}

func TestAWalkKeepsTheChargeAndTheDragonsLeaveFromWhereTheCasterIs(t *testing.T) {
	zoneLayerState, reg := aDragonFlightWorld(t)

	runTicks(zoneLayerState, reg, 10, 30, map[uint64][]sim.Action[*zonelayerstate.State]{
		10: {flightAt(state.Vec{X: 1200, Y: 800})},
		20: {walkWest()},
		30: {flightAt(state.Vec{X: 1200, Y: 800})},
	})

	dragons, sent := dragonsOf(zoneLayerState)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if !sent || dragons.Origin.X >= 800 || dragons.Origin != body.Position() &&
		dragons.Origin.X < body.Position().X {
		t.Fatalf("the dragons are %+v, %v and the caster at %v: want them sent from where the "+
			"caster walked to", dragons, sent, body.Position())
	}
}

func TestAReleaseWhileWalkingDoesNotStopTheWalk(t *testing.T) {
	zoneLayerState, reg := aDragonFlightWorld(t)

	runTicks(zoneLayerState, reg, 10, 200, map[uint64][]sim.Action[*zonelayerstate.State]{
		10: {flightAt(state.Vec{X: 1200, Y: 800})},
		11: {walkWest()},
		30: {flightAt(state.Vec{X: 1200, Y: 800})},
	})

	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Position() != (state.Vec{X: 500, Y: 800}) {
		t.Fatalf("the caster is at %v, want it at the end of its walk (500, 800)", body.Position())
	}
}

func TestAChargeSlowsTheWalkToThePercentOfTheConfiguration(t *testing.T) {
	distance := func(charging bool) int32 {
		zoneLayerState, reg := aDragonFlightWorld(t)
		byTick := map[uint64][]sim.Action[*zonelayerstate.State]{11: {walkWest()}}
		if charging {
			byTick[10] = []sim.Action[*zonelayerstate.State]{flightAt(state.Vec{X: 1200, Y: 800})}
		}
		runTicks(zoneLayerState, reg, 10, 30, byTick)
		body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
		return 800 - body.Position().X
	}

	free, slowed := distance(false), distance(true)
	// the test configuration slows a charging walk to 50 percent
	if free <= 0 || slowed*2 < free-4 || slowed*2 > free+4 {
		t.Fatalf("the walk went %d units free and %d charging, want half", free, slowed)
	}
}

func TestDragonFlightIsNotPressedBeforeItsCooldownOrAtTheCaster(t *testing.T) {
	zoneLayerState, reg := aDragonFlightWorld(t)

	runTicks(zoneLayerState, reg, 10, 80, map[uint64][]sim.Action[*zonelayerstate.State]{
		10: {flightAt(state.Vec{X: 800, Y: 800})}, // at the caster: no charge
		11: {flightAt(state.Vec{X: 800, Y: 900})}, // the press
		12: {flightAt(state.Vec{X: 800, Y: 900})}, // the release: ready at 72
		71: {flightAt(state.Vec{X: 800, Y: 900})}, // before the cooldown: nothing
	})
	charging := len(zoneLayerState.CharacterActivities(1))

	if ready := readyAtOf(zoneLayerState, action.DragonFlightSkillID); ready != 72 ||
		charging != 0 {
		t.Fatalf("the skill is ready at %d and %d charges run, want 72 and none", ready, charging)
	}
}
