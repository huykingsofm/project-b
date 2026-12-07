package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

const (
	// zoneLayerCharacterAutoModeRunActionPathPoints is how many points the way of a character in
	// auto mode has at most.
	zoneLayerCharacterAutoModeRunActionPathPoints = 512

	// autoModeFleeReactions is how many reactions of the character a way that it runs away along is
	// long: the distance it goes in that many reactions at the speed that it has.
	autoModeFleeReactions = 3
)

// ZoneLayerCharacterAutoModeRunAction is what a character in auto mode does each time that it
// reacts: it works out what to do (state.AutoMode) and sets itself again for ReactionTicks ticks
// later, as long as the character is in the zonelayer, alive and in auto mode.
//
//   - While it runs away (state.AutoMode.AlarmUntilTick has not come, or a person is within the
//     threat range), it goes along the line away from where the threat is, within the activity
//     range of its home, and goes after nothing. It plans the flight once: while the walk of a
//     flight is on, it plans no other; when the flight ends it goes on as below.
//   - A walk that is on (a flight, the way back to its patrol range, a patrol) is not planned
//     again; only a walk to a target that it goes after is, at each reaction.
//   - A target that it goes after stays its focus while it is a target, is within the chase range
//     of where the character is and within the activity range of its home; else the focus is
//     dropped.
//   - With no focus, it takes the nearest target within its engage range and within the activity
//     range of its home, wherever it is.
//   - With no focus (or before the focus, with ItemsFirst), it goes to the nearest item that it
//     picks up (autoWantsItem) within its sight and the activity range of its home, and picks it up
//     when its body is within the pickup radius; with no way to the item it does as it does with
//     none.
//   - With no focus and no target, and out of its patrol range, the character goes back to it.
//   - With a focus, it uses on it each skill that it owns that is within reach and ready (in the
//     order that it owns them), and when it uses none goes toward it, to within half the widest
//     reach of its skills, by the way that the server works out for it.
//   - With no focus and in its patrol range, it walks to a place near it by chance, with the chance
//     of its patrol move percent, not farther than its patrol max distance, or stays; with a
//     patrol range of 0 it stays at home.
//
// A target must also be within the sight of the character: it is not engaged beyond it and is
// let go when it goes out of it. The action ends when the mode is not the round it was made for.
type ZoneLayerCharacterAutoModeRunAction struct {
	CharacterID state.CharacterID
	Round       uint32
}

// decodeZoneLayerCharacterAutoModeRunAction reads what Encode wrote.
func decodeZoneLayerCharacterAutoModeRunAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterAutoModeRunAction, error) {
	action := ZoneLayerCharacterAutoModeRunAction{
		CharacterID: reader.Uint[state.CharacterID](), Round: reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterAutoModeRunAction) ID() sim.ActionID {
	return ZoneLayerCharacterAutoModeRunActionID
}

func (action ZoneLayerCharacterAutoModeRunAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterAutoModeRunAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterAutoModeRunAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply works out what the character does and sets the action again.
func (action ZoneLayerCharacterAutoModeRunAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	character, ok := zoneLayerState.CharacterByID(action.CharacterID)
	body, found := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	auto := character.Auto()
	if !ok || !found || character.Health() <= 0 || !auto.Enabled ||
		auto.Round != action.Round || auto.ReactionTicks == 0 {
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil {
		registry.ToSelfAt(context.Tick+1, action)
		return
	}
	registry.ToSelfAt(context.Tick+uint64(auto.ReactionTicks), action)
	tiles := zone.TileMap().WithOccupancy(zoneLayerState.Occupancy())
	here := body.Position()
	var speed int32
	pathTo := func(goal state.Vec) []state.Vec {
		return tiles.FindPath(
			here, goal, body.Radius(), speed,
			tilemap.PathOptions{MaxPoints: zoneLayerCharacterAutoModeRunActionPathPoints},
		)
	}
	follow := func(points []state.Vec) {
		registry.ToSelf(ZoneLayerCharacterMoveToReplaceAction{CharacterID: action.CharacterID})
		registry.ToSelf(ZoneLayerCharacterMoveToAction{
			CharacterID: action.CharacterID, Walk: tilemap.NewWalk(points),
		})
	}
	goTo := func(goal state.Vec) bool {
		points := pathTo(goal)
		if len(points) == 0 {
			return false
		}
		follow(points)
		return true
	}

	focus := auto.Focus
	if focus != 0 && !action.keeps(zoneLayerState, character, here, focus) {
		focus = 0
		zoneLayerState.SetAutoFocus(action.CharacterID, 0)
	}
	outOfPatrol := distanceSquared(here, auto.Home) > rangeSquared(auto.PatrolRange)
	alarmed := auto.AlarmUntilTick > context.Tick
	fleeFrom, threatened := action.nearestThreat(zoneLayerState, character, here)
	if threatened && auto.AlarmTicks > 0 {
		// a person that comes near alarms it like a hit does, so that it runs on after the person
		// is out of the threat range and not for one reaction, which a walk about would replace
		zoneLayerState.StartCharacterAlarm(
			action.CharacterID, fleeFrom, context.Tick+uint64(auto.AlarmTicks),
		)
		alarmed = true
	} else if alarmed {
		fleeFrom = auto.FleeFrom
	}
	fleeing := alarmed || threatened
	if focus == 0 && !fleeing {
		if target, ok := action.nearestTarget(zoneLayerState, character, here); ok {
			focus = target
			zoneLayerState.SetAutoFocus(action.CharacterID, focus)
		}
	}
	// a walk that is on is left to end: a character plans a new one only for a target (below),
	// and a flight that is on (a walk in the run gait) is not planned again, whatever the threat
	// does
	walks := characterWalks(zoneLayerState, action.CharacterID)
	wantedItem, wantsItem := entity.ItemEntity{}, false
	if !fleeing && (auto.ItemsFirst || focus == 0) {
		wantedItem, wantsItem = action.nearestWantedItem(registry, zoneLayerState, character, here)
	}
	flightIsOn := walks && character.Gait() == state.GaitRun
	gait := state.GaitWalk
	if runRulesByKind[auto.RunWhen](alarmed, threatened, focus != 0) {
		gait = state.GaitRun
	}
	zoneLayerState.SetCharacterGait(action.CharacterID, gait, 0)
	character, _ = zoneLayerState.CharacterByID(action.CharacterID)
	speed = speedPerTickAt(registry.Config(), zoneLayerState, tiles, character, here)
	goesToItem := wantsItem && action.pursueItem(
		registry, wantedItem, body, plan, goTo,
	)
	switch {
	case fleeing:
		if !flightIsOn {
			action.runAway(here, fleeFrom, speed, pathTo, follow, character)
		}
	case goesToItem:
	case focus != 0:
		skills := character.Skills()
		cast := false
		for _, skill := range skills {
			if zoneLayerCharacterCanCast(
				context, registry.Config(), zoneLayerState, action.CharacterID, focus, skill.ID,
			) {
				plan.Append(ZoneLayerCharacterSkillCastAction{
					CharacterID: action.CharacterID, SkillID: skill.ID, TargetCharacterID: focus,
				})
				cast = true
			}
		}
		if cast {
			return
		}
		victim, _ := zoneLayerState.CharacterEntityByCharacterID(focus)
		var reach int32
		for _, skill := range skills {
			skillReach, _ := zoneLayerCharacterSkillReachOf(
				registry.Config(), zoneLayerState, action.CharacterID, skill.ID,
			)
			reach = max(reach, skillReach)
		}
		// the place where the body stops to hit: along the line from the target to the attacker,
		// half the widest reach of its skills away from the body of the target
		goal := tilemap.PointAlong(
			victim.Position(), here, victim.Radius()+reach/2,
		)
		// a target that there is no way to is let go: the character goes back or walks about
		if !goTo(goal) && here != goal {
			zoneLayerState.SetAutoFocus(action.CharacterID, 0)
		}
	case walks:
	case outOfPatrol:
		goTo(tilemap.PointAlong(auto.Home, here, auto.PatrolRange/2))
	case auto.PatrolRange > 0 && context.Rand.IntN(100) < int(auto.PatrolMovePercent):
		limit := tilemap.PlaceLimit{
			Center: auto.Home, Range: auto.PatrolRange,
			MaxDistance: auto.PatrolMaxDistance,
		}
		if place, ok := tiles.RandomNearbyPlace(here, body.Radius(), limit, context.Rand); ok {
			goTo(place)
		}
	}
}

// nearestWantedItem is the nearest item that the character picks up (autoWantsItem) within its
// sight and within the activity range of its home.
func (action ZoneLayerCharacterAutoModeRunAction) nearestWantedItem(
	registry *sim.ActionRegistry[*zonelayerstate.State], zoneLayerState *zonelayerstate.State,
	character zonelayerstate.Character, here state.Vec,
) (entity.ItemEntity, bool) {
	auto := character.Auto()
	if auto.PickupGroups == 0 {
		return entity.ItemEntity{}, false
	}
	return zoneLayerState.NearestItemEntity(
		here, character.FinalStats(zoneLayerState.Tick()).SightUnits,
		func(item entity.ItemEntity) bool {
			near := distanceSquared(auto.Home, item.Position()) <= rangeSquared(auto.ActivityRange)
			return near && autoWantsItem(registry.Config(), character, item)
		},
	)
}

// pursueItem picks the item up when the body is within the pickup radius of it, and else walks
// toward it. It says false when there is no way to the item, so that the character does what it
// does without an item at this reaction.
func (action ZoneLayerCharacterAutoModeRunAction) pursueItem(
	registry *sim.ActionRegistry[*zonelayerstate.State], item entity.ItemEntity,
	body entity.CharacterEntity, plan *sim.Plan[*zonelayerstate.State], goTo func(state.Vec) bool,
) bool {
	radius := int32(zoneLayerCharacterItemPickupActionRadius.Get(registry.Config()))
	if item.BoundingBox().Grown(radius).Intersects(body.BoundingBox()) {
		plan.Append(ZoneLayerCharacterItemPickupAction{
			CharacterID: action.CharacterID, ItemEntityID: item.ID(),
		})
		return true
	}
	return goTo(tilemap.PointAlong(item.Position(), body.Position(), radius/2))
}

// characterWalks says whether the character is going through the points of a move.
func characterWalks(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
) bool {
	for _, running := range zoneLayerState.CharacterActivities(characterID) {
		if running.Activity.Kind() == WalkActivityKindID {
			return true
		}
	}
	return false
}

// nearestThreat is where the nearest person within the threat range of the character is, when its
// rule of running is the one that a threat sets off, and whether there is one.
func (action ZoneLayerCharacterAutoModeRunAction) nearestThreat(
	zoneLayerState *zonelayerstate.State, character zonelayerstate.Character, here state.Vec,
) (state.Vec, bool) {
	auto := character.Auto()
	if auto.RunWhen != state.RunThreatened || auto.ThreatRange <= 0 {
		return state.Vec{}, false
	}
	person, found := zoneLayerState.NearestCharacter(
		here, auto.ThreatRange, func(other zonelayerstate.Character, _ state.Vec) bool {
			return !other.Species().IsMonster() && other.Health() > 0
		},
	)
	body, hasBody := zoneLayerState.CharacterEntityByCharacterID(person)
	return body.Position(), found && hasBody
}

// runAway sends the character along the line away from the place that it flees from, as far as it
// goes in autoModeFleeReactions reactions, and not out of its activity range. When that way is
// shorter than the shortest that the character wants (FleeMinDistance) it tries the other way, the
// line toward the place, and when neither is long enough it takes the longer.
func (action ZoneLayerCharacterAutoModeRunAction) runAway(
	here, from state.Vec, speed int32, pathTo func(state.Vec) []state.Vec,
	follow func([]state.Vec),
	character zonelayerstate.Character,
) {
	auto := character.Auto()
	reach := speed * int32(auto.ReactionTicks) * autoModeFleeReactions
	deltaX, deltaY := here.X-from.X, here.Y-from.Y
	if deltaX == 0 && deltaY == 0 {
		deltaX = 1
	}
	scale := reach/max(abs32(deltaX), abs32(deltaY)) + 1
	var best []state.Vec
	var bestDistance int64 = -1
	for _, sign := range [...]int32{1, -1} {
		toward := state.Vec{X: here.X + sign*deltaX*scale, Y: here.Y + sign*deltaY*scale}
		goal := tilemap.PointAlong(here, toward, reach)
		if distanceSquared(auto.Home, goal) > rangeSquared(auto.ActivityRange) {
			goal = tilemap.PointAlong(auto.Home, goal, auto.ActivityRange)
		}
		points := pathTo(goal)
		if len(points) == 0 {
			continue
		}
		distance := distanceSquared(here, points[len(points)-1])
		if distance >= rangeSquared(auto.FleeMinDistance) {
			follow(points)
			return
		}
		if distance > bestDistance {
			best, bestDistance = points, distance
		}
	}
	if best != nil {
		follow(best)
	}
}

// abs32 is the size of a number, without its sign.
func abs32(number int32) int32 {
	if number < 0 {
		return -number
	}
	return number
}

// keeps says whether the character goes on after the focus: it is a living target within the chase
// range of the character and within the activity range of its home.
func (action ZoneLayerCharacterAutoModeRunAction) keeps(
	zoneLayerState *zonelayerstate.State, character zonelayerstate.Character, here state.Vec,
	focus state.CharacterID,
) bool {
	target, ok := zoneLayerState.CharacterByID(focus)
	victim, found := zoneLayerState.CharacterEntityByCharacterID(focus)
	auto := character.Auto()
	sight := character.FinalStats(zoneLayerState.Tick()).SightUnits
	return ok && found && action.isTarget(character, target) &&
		zonelayerstate.SeesFootprint(here, sight, state.FootprintOf(victim)) &&
		distanceSquared(here, victim.Position()) <= rangeSquared(auto.ChaseRange) &&
		distanceSquared(auto.Home, victim.Position()) <= rangeSquared(auto.ActivityRange)
}

// nearestTarget is the nearest target within the engage range and the sight of the character and
// within the activity range of its home.
func (action ZoneLayerCharacterAutoModeRunAction) nearestTarget(
	zoneLayerState *zonelayerstate.State, character zonelayerstate.Character, here state.Vec,
) (state.CharacterID, bool) {
	auto := character.Auto()
	accept := func(other zonelayerstate.Character, at state.Vec) bool {
		return action.isTarget(character, other) &&
			distanceSquared(auto.Home, at) <= rangeSquared(auto.ActivityRange)
	}
	return zoneLayerState.NearestCharacter(
		here, min(auto.EngageRange, character.FinalStats(zoneLayerState.Tick()).SightUnits), accept,
	)
}

// isTarget says whether the other character is a living target of the character.
func (action ZoneLayerCharacterAutoModeRunAction) isTarget(
	character, other zonelayerstate.Character,
) bool {
	return other.CharacterID() != action.CharacterID && other.Health() > 0 &&
		character.Auto().TargetKinds.IsTarget(
			other.Species(), other.Group().ID, character.Group().ID,
		)
}

// rangeSquared is the square of a range, in units.
func rangeSquared(units int32) int64 { return int64(units) * int64(units) }

// distanceSquared is the square of the distance between two positions, in units.
func distanceSquared(from, to state.Vec) int64 {
	deltaX, deltaY := int64(from.X)-int64(to.X), int64(from.Y)-int64(to.Y)
	return deltaX*deltaX + deltaY*deltaY
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterAutoModeRunAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.Round))
}
