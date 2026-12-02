package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// zoneLayerCharacterAutoModeRunActionPathPoints is how many points the way of a character in auto
// mode has at most.
const zoneLayerCharacterAutoModeRunActionPathPoints = 512

// ZoneLayerCharacterAutoModeRunAction is what a character in auto mode does each time that it
// reacts: it works out what to do (state.AutoMode) and sets itself again for ReactionTicks ticks
// later, as long as the character is in the zonelayer, alive and in auto mode.
//
//   - A target that it goes after stays its focus while it is a target, is within the chase range
//     of where the character is and within the activity range of its home; else the focus is
//     dropped.
//   - With no focus and out of its patrol range, the character goes back to it, before it looks
//     for a target.
//   - With no focus and within its patrol range, it takes the nearest target within its engage
//     range and within the activity range of its home.
//   - With a focus, it hits it with the normal attack when that is within reach and not on its
//     cooldown, and else goes toward it by the way that the server works out for it.
//   - With no focus and in its patrol range, it walks to a place near it by chance, half of the
//     times, not farther than it goes in one reaction, or stays.
type ZoneLayerCharacterAutoModeRunAction struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterAutoModeRunAction reads what Encode wrote.
func decodeZoneLayerCharacterAutoModeRunAction(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterAutoModeRunAction, error) {
	a := ZoneLayerCharacterAutoModeRunAction{CharacterID: r.Uint[state.CharacterID]()}
	return a, r.Err()
}

func (a ZoneLayerCharacterAutoModeRunAction) ID() sim.ActionID {
	return ZoneLayerCharacterAutoModeRunActionID
}

func (a ZoneLayerCharacterAutoModeRunAction) Priority() int16 { return PriorityIntent }

func (a ZoneLayerCharacterAutoModeRunAction) Actor() any { return a.CharacterID }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerCharacterAutoModeRunAction) Clone() sim.Action[*zonelayerstate.State] { return a }

// Apply works out what the character does and sets the action again.
func (a ZoneLayerCharacterAutoModeRunAction) Apply(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	p *sim.Plan[*zonelayerstate.State],
) {
	ch, ok := s.CharacterByID(a.CharacterID)
	body, found := s.CharacterEntityByCharacterID(a.CharacterID)
	auto := ch.Auto()
	if !ok || !found || ch.Health() <= 0 || !auto.Enabled || auto.ReactionTicks == 0 {
		return
	}
	zone, err := r.Get[zonestate.ReadOnlyZoneState](s.ZoneID())
	if err != nil {
		r.ToSelfAt(c.Tick+1, a)
		return
	}
	r.ToSelfAt(c.Tick+uint64(auto.ReactionTicks), a)
	tiles := zone.TileMap().WithOccupancy(s.Occupancy())
	here := body.Position()
	speed := s.SpeedPerTick(ch)
	goTo := func(goal state.Vec) bool {
		points := tiles.FindPath(
			here, goal, body.Radius(), speed,
			tilemap.PathOptions{MaxPoints: zoneLayerCharacterAutoModeRunActionPathPoints},
		)
		if len(points) == 0 {
			return false
		}
		r.ToSelf(ZoneLayerCharacterMoveToReplaceAction{CharacterID: a.CharacterID})
		r.ToSelf(ZoneLayerCharacterMoveToAction{
			CharacterID: a.CharacterID, Walk: tilemap.NewWalk(points),
		})
		return true
	}

	focus := auto.Focus
	if focus != 0 && !a.keeps(s, ch, here, focus) {
		focus = 0
		s.SetAutoFocus(a.CharacterID, 0)
	}
	outOfPatrol := distanceSquared(here, auto.Home) > rangeSquared(auto.PatrolRange)
	if focus == 0 && !outOfPatrol {
		if target, ok := a.nearestTarget(s, ch, here); ok {
			focus = target
			s.SetAutoFocus(a.CharacterID, focus)
		}
	}
	switch {
	case focus != 0:
		if zoneLayerCharacterCanCast(c, s, a.CharacterID, focus, NormalAttackSkillID) {
			p.Append(ZoneLayerCharacterSkillCastAction{
				CharacterID: a.CharacterID, TargetID: focus, SkillID: NormalAttackSkillID,
			})
			return
		}
		victim, _ := s.CharacterEntityByCharacterID(focus)
		reach, _ := zoneLayerCharacterSkillReachOf(s, a.CharacterID, NormalAttackSkillID)
		// the place where the body stops to hit: along the line from the target to the attacker,
		// half the reach of the attack away from the body of the target
		goal := tilemap.PointAlong(
			victim.Position(), here, victim.Radius()+reach/2,
		)
		// a target that there is no way to is let go: the character goes back or walks about
		if !goTo(goal) && here != goal {
			s.SetAutoFocus(a.CharacterID, 0)
		}
	case outOfPatrol:
		goTo(tilemap.PointAlong(auto.Home, here, auto.PatrolRange/2))
	case c.Rand.IntN(2) == 0:
		limit := tilemap.PlaceLimit{
			Center: auto.Home, Range: auto.PatrolRange,
			MaxDistance: speed * int32(auto.ReactionTicks),
		}
		if place, ok := tiles.RandomNearbyPlace(here, body.Radius(), limit, c.Rand); ok {
			goTo(place)
		}
	}
}

// keeps says whether the character goes on after the focus: it is a living target within the chase
// range of the character and within the activity range of its home.
func (a ZoneLayerCharacterAutoModeRunAction) keeps(
	s *zonelayerstate.State, ch zonelayerstate.Character, here state.Vec, focus state.CharacterID,
) bool {
	target, ok := s.CharacterByID(focus)
	victim, found := s.CharacterEntityByCharacterID(focus)
	auto := ch.Auto()
	return ok && found && a.isTarget(ch, target) &&
		distanceSquared(here, victim.Position()) <= rangeSquared(auto.ChaseRange) &&
		distanceSquared(auto.Home, victim.Position()) <= rangeSquared(auto.ActivityRange)
}

// nearestTarget is the nearest target within the engage range of the character and within the
// activity range of its home.
func (a ZoneLayerCharacterAutoModeRunAction) nearestTarget(
	s *zonelayerstate.State, ch zonelayerstate.Character, here state.Vec,
) (state.CharacterID, bool) {
	auto := ch.Auto()
	accept := func(other zonelayerstate.Character, at state.Vec) bool {
		return a.isTarget(ch, other) &&
			distanceSquared(auto.Home, at) <= rangeSquared(auto.ActivityRange)
	}
	return s.NearestCharacter(here, auto.EngageRange, accept)
}

// isTarget says whether the other character is a living target of the character.
func (a ZoneLayerCharacterAutoModeRunAction) isTarget(ch, other zonelayerstate.Character) bool {
	return other.CharacterID() != a.CharacterID && other.Health() > 0 &&
		ch.Auto().TargetKinds.IsTarget(other.Species(), other.Group().ID, ch.Group().ID)
}

// rangeSquared is the square of a range, in units.
func rangeSquared(units int32) int64 { return int64(units) * int64(units) }

// distanceSquared is the square of the distance between two positions, in units.
func distanceSquared(a, b state.Vec) int64 {
	dx, dy := int64(a.X)-int64(b.X), int64(a.Y)-int64(b.Y)
	return dx*dx + dy*dy
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterAutoModeRunAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
}
