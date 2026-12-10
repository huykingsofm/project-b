package action_test

import (
	"github.com/huykingsofm/project-b/server/game/testkit"
	"math"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// testStable is a StableReader that holds the state of one zone, with the ID 1.
type testStable struct{ zone *zonestate.State }

func (testStable testStable) Read(id sim.StateID) (sim.State, error) {
	if id != 1 || testStable.zone == nil {
		return nil, sim.ErrStateNotFound
	}
	return testStable.zone, nil
}

func newMoveTestWorld(
	t *testing.T, zonePublished bool,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 100, 3, 12), state.Vec{X: 96, Y: 160})
	reg := &sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	if zonePublished {
		tiles := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil)
		reg.Stable = testStable{zone: zonestate.NewState(9, tiles)}
	} else {
		reg.Stable = testStable{}
	}
	return zoneLayerState, reg
}

func TestAMoveToGoesStraightToThePointByTheSpeedOfTheCharacterEachTick(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	to := state.Vec{X: 300, Y: start.Position().Y}

	(action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{to}),
	}).Apply(
		&sim.Context{Tick: 10}, moveTestWorld, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	// what runs at the next tick is the copy that the run set for it
	self := reg.TakeSelf()
	if len(self) != 1 {
		t.Fatalf("the action set itself %d times for the next tick, want once", len(self))
	}
	self[0].Action.Apply(&sim.Context{Tick: 11}, moveTestWorld, reg,
		sim.NewPlan[*zonelayerstate.State]())

	end, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	if got := end.Position().X - start.Position().X; got != 6 {
		t.Fatalf("the character went %d units in 2 ticks at a speed of 3, want 6", got)
	}
	if end.Facing() != 0 {
		t.Fatalf("the character looks %d, want east (0)", end.Facing())
	}
}

func TestAMoveToEndsWhenTheCharacterIsAtThePoint(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	to := state.Vec{X: start.Position().X + 4, Y: start.Position().Y}
	var run sim.Action[*zonelayerstate.State] = action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{to}),
	}
	for tick := uint64(10); tick < 20; tick++ {
		run.Apply(&sim.Context{Tick: tick}, moveTestWorld, reg,
			sim.NewPlan[*zonelayerstate.State]())
		self := reg.TakeSelf()
		if len(self) == 0 {
			break
		}
		run = self[0].Action
	}
	end, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	if end.Position() != to {
		t.Fatalf("the character is at %+v, want %+v", end.Position(), to)
	}
	if len(reg.TakeSelf()) != 0 {
		t.Fatal("the action went on after the character was at the point")
	}
}

func TestAMoveToGoesThroughEachPointInOrderAndStopsAtTheLastOne(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	corner := state.Vec{X: start.Position().X + 6, Y: start.Position().Y}
	last := state.Vec{X: corner.X, Y: corner.Y + 6}
	var run sim.Action[*zonelayerstate.State] = action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{corner, last}),
	}
	var seen []state.Vec
	for tick := uint64(10); tick < 30; tick++ {
		run.Apply(&sim.Context{Tick: tick}, moveTestWorld, reg,
			sim.NewPlan[*zonelayerstate.State]())
		body, _ := moveTestWorld.CharacterEntityByCharacterID(1)
		seen = append(seen, body.Position())
		self := reg.TakeSelf()
		if len(self) == 0 {
			break
		}
		run = self[0].Action
	}
	want := []state.Vec{
		{X: corner.X - 3, Y: corner.Y}, corner,
		{X: corner.X, Y: corner.Y + 3}, last,
	}
	if !slices.Equal(seen, want) {
		t.Fatalf("the character was at %+v, want %+v", seen, want)
	}
}

func TestAMoveToEndsWhereAWallStopsTheStep(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 100, 3, 12), state.Vec{X: 240, Y: 160})
	tiles := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, tilemaptest.Block(16, 8, 4, 4))
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		Stable: testStable{zone: zonestate.NewState(9, tiles)},
	}
	run := action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 400, Y: 160}}),
	}

	// the wall starts at 256, so a body of radius 12 stops at 243
	run.Apply(&sim.Context{Tick: 10}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State]())
	self := reg.TakeSelf()
	self[0].Action.Apply(&sim.Context{Tick: 11}, zoneLayerState, reg,
		sim.NewPlan[*zonelayerstate.State]())

	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Position().X != 243 || len(reg.TakeSelf()) != 0 {
		t.Fatalf("the character is at %+v, want it stopped at 243 with the move over",
			body.Position())
	}
}

func TestAMoveToEndsWhereAStaticEntityStopsTheStepAndGoesOnWhenItIsGone(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	tiles := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil)
	zoneLayerState.PrepareOccupancy(tiles.WidthCells(), tiles.HeightCells())
	// a gate of 4 by 4 cells whose west side is at 256, like the wall of the test above
	rock := zoneLayerState.AddStaticEntity(state.StaticSpec{
		TypeID: 5, Origin: state.Vec{X: 256, Y: 128}, Width: 4, Height: 4, Scale: 1000,
		Collision: tilemaptest.Offsets(4, 4),
	})
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 100, 3, 12), state.Vec{X: 240, Y: 160})
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		Stable: testStable{zone: zonestate.NewState(9, tiles)},
	}
	walkEast := func(from int32) action.ZoneLayerCharacterMoveToAction {
		return action.ZoneLayerCharacterMoveToAction{
			CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: from + 160, Y: 160}}),
		}
	}

	walkEast(240).Apply(&sim.Context{Tick: 10}, zoneLayerState, reg,
		sim.NewPlan[*zonelayerstate.State]())
	reg.TakeSelf()[0].Action.Apply(
		&sim.Context{Tick: 11}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Position().X != 243 {
		t.Fatalf("the character is at %+v, want it stopped by the rock at 243", body.Position())
	}

	zoneLayerState.RemoveStaticEntity(rock)
	walkEast(243).Apply(&sim.Context{Tick: 12}, zoneLayerState, reg,
		sim.NewPlan[*zonelayerstate.State]())
	body, _ = zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Position().X <= 243 {
		t.Fatalf("the character is at %+v, want it to go on once the rock is gone", body.Position())
	}
}

func TestTheCloneOfAMoveToSharesItsPointsWithNothing(t *testing.T) {
	action := action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 1, Y: 2}, {X: 3, Y: 4}}),
	}
	if err := aliasing.Disjoint(action, action.Clone()); err != nil {
		t.Fatalf("the clone shares memory with the action: %v", err)
	}
}

func TestAMoveToKeepsToTheLineFromWhereItBeganAndDoesNotBendWithTheRounding(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	to := state.Vec{X: 500, Y: 270} // about 22 degrees
	var run sim.Action[*zonelayerstate.State] = action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{to}),
	}
	deltaX, deltaY := float64(to.X-start.Position().X), float64(to.Y-start.Position().Y)
	length := math.Hypot(deltaX, deltaY)
	for tick := uint64(10); tick < 400; tick++ {
		run.Apply(&sim.Context{Tick: tick}, moveTestWorld, reg,
			sim.NewPlan[*zonelayerstate.State]())
		body, _ := moveTestWorld.CharacterEntityByCharacterID(1)
		at := body.Position()
		offX, offY := float64(at.X-start.Position().X), float64(at.Y-start.Position().Y)
		off := math.Abs(deltaY*offX-deltaX*offY) / length
		if off > 0.75 {
			t.Fatalf("at tick %d the character is %+v, %.2f units off the line", tick, at, off)
		}
		self := reg.TakeSelf()
		if len(self) == 0 {
			break
		}
		run = self[0].Action
	}
	if body, _ := moveTestWorld.CharacterEntityByCharacterID(1); body.Position() != to {
		t.Fatalf("the character is at %+v, want %+v", body.Position(), to)
	}
}

func TestAMoveToLooksTheWayOfItsStretchTheWholeWayAndDoesNotFlickerAtItsEnd(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	// the stretch goes at about 10 degrees, and a step of 3 units rounds to (3, 0) and (3, 1)
	var run sim.Action[*zonelayerstate.State] = action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1,
		Walk: tilemap.NewWalk([]state.Vec{
			{X: start.Position().X + 500, Y: start.Position().Y + 92},
		}),
	}
	var facings []state.Facing
	for tick := uint64(10); tick < 400; tick++ {
		run.Apply(&sim.Context{Tick: tick}, moveTestWorld, reg,
			sim.NewPlan[*zonelayerstate.State]())
		body, _ := moveTestWorld.CharacterEntityByCharacterID(1)
		facings = append(facings, body.Facing())
		self := reg.TakeSelf()
		if len(self) == 0 {
			break
		}
		run = self[0].Action
	}
	for _, facing := range facings {
		if facing != facings[0] {
			t.Fatalf("the facings along one stretch are %v, want one", facings)
		}
	}
}

func TestAMoveToWhoseWalkAnotherIntentEndedStopsAtTheNextTick(t *testing.T) {
	for name, replace := range map[string]func(st *zonelayerstate.State){
		"a later move": func(zoneLayerState *zonelayerstate.State) {
			(action.ZoneLayerCharacterMoveToAction{
				CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 90, Y: 160}}),
			}).
				Apply(&sim.Context{Tick: 11}, zoneLayerState,
					&sim.ActionRegistry[*zonelayerstate.State]{
						Stable: testStable{zone: nil},
					}, sim.NewPlan[*zonelayerstate.State]())
		},
		"an attack": func(zoneLayerState *zonelayerstate.State) {
			(action.ZoneLayerCharacterNormalAttackTriggerAction{CharacterID: 1, TargetID: 99}).
				Apply(&sim.Context{Tick: 11}, zoneLayerState,
					&sim.ActionRegistry[*zonelayerstate.State]{},
					sim.NewPlan[*zonelayerstate.State]())
		},
	} {
		moveTestWorld, reg := newMoveTestWorld(t, true)
		(action.ZoneLayerCharacterMoveToAction{
			CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 300, Y: 160}}),
		}).
			Apply(&sim.Context{Tick: 10}, moveTestWorld, reg, sim.NewPlan[*zonelayerstate.State]())
		self := reg.TakeSelf()
		replace(moveTestWorld)
		before, _ := moveTestWorld.CharacterEntityByCharacterID(1)

		self[0].Action.Apply(
			&sim.Context{Tick: 11}, moveTestWorld, reg, sim.NewPlan[*zonelayerstate.State](),
		)

		after, _ := moveTestWorld.CharacterEntityByCharacterID(1)
		if after.Position() != before.Position() || len(reg.TakeSelf()) != 0 {
			t.Errorf("%s: the replaced move went on to %+v", name, after.Position())
		}
	}
}

func TestAMoveToWaitsForTheZoneThatHasNotPublishedItsState(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, false)
	(action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 300, Y: 160}}),
	}).Apply(
		&sim.Context{Tick: 10}, moveTestWorld, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	if len(reg.TakeSelf()) != 1 {
		t.Fatal("the action did not try again at the next tick")
	}
}

func TestACharacterWithNoSpeedDoesNotMove(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	character, _ := moveTestWorld.RemoveCharacterEntityToMove(1)
	stats := character.Stats()
	stats.WalkSpeedPerSecond = 0
	character.SetStats(stats)
	moveTestWorld.AddCharacterEntity(character, state.Vec{X: 96, Y: 160})
	(action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 300, Y: 160}}),
	}).Apply(
		&sim.Context{Tick: 10}, moveTestWorld, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	entity, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	if entity.Position() != (state.Vec{X: 96, Y: 160}) {
		t.Fatalf("a character with no speed moved to %+v", entity.Position())
	}
}

// the slots of the inventory, of the equipment, of the skills and of the items used of a character
// of a test
const (
	testInventorySlotCount  = 20
	testEquipmentSlotCount  = 8
	testSkillSlotCount      = 6
	testUsableItemSlotCount = 6
)

// newCharacter is a character of the values of a test, which are never invalid.
func newCharacter(
	characterID state.CharacterID, name string, maxHealth, speed, radius int32,
) zonelayerstate.Character {
	stats := state.CharacterStats{
		MaxHealth: maxHealth, PhysicalAttack: 1, WalkSpeedPerSecond: speed, Radius: radius,
	}
	character, err := zonelayerstate.NewCharacterOfTemplate(characterID, state.CharacterTemplate{
		Name: name, Stats: stats, InventorySlotCount: testInventorySlotCount,
		EquipmentSlotCount: testEquipmentSlotCount, SkillSlotCount: testSkillSlotCount,
		UsableItemSlotCount: testUsableItemSlotCount,
		Skills: state.Skills{
			state.Skill{ID: action.NormalAttackSkillID},
		},
	}, state.Group{}, 0)
	if err != nil {
		panic(err)
	}
	return character
}
