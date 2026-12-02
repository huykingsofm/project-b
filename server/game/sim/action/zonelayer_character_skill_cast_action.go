package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSkillCastAction is a character casting a skill that it owns on a target,
// another character of the zonelayer. It is an order, so it replaces the move that the character
// is on. It does nothing more than ask the skill for its actions in the zonelayer
// (zoneLayerCasting) and add them to the plan: what the skill does is the business of those
// actions. It does nothing when the character is dead, is not in the zonelayer, does not own the
// skill, or owns one that has no action in a zonelayer. A skill that also works in another scope
// has a method for that scope and a cast of its own there (R0).
type ZoneLayerCharacterSkillCastAction struct {
	CharacterID state.CharacterID
	TargetID    state.CharacterID // the character it is cast on
	SkillID     state.SkillID
}

// zoneLayerCasting is a skill that works in a zonelayer: the action that it adds there.
type zoneLayerCasting interface {
	ZoneLayerAction(CastContext) sim.Action[*zonelayerstate.State]
}

// decodeZoneLayerCharacterSkillCastAction reads what Encode wrote.
func decodeZoneLayerCharacterSkillCastAction(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSkillCastAction, error) {
	a := ZoneLayerCharacterSkillCastAction{
		CharacterID: r.Uint[state.CharacterID](),
		TargetID:    r.Uint[state.CharacterID](),
		SkillID:     r.Uint[state.SkillID](),
	}
	return a, r.Err()
}

func (a ZoneLayerCharacterSkillCastAction) ID() sim.ActionID {
	return ZoneLayerCharacterSkillCastActionID
}

func (a ZoneLayerCharacterSkillCastAction) Priority() int16 { return PriorityIntent }

func (a ZoneLayerCharacterSkillCastAction) Actor() any { return a.CharacterID }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerCharacterSkillCastAction) Clone() sim.Action[*zonelayerstate.State] {
	return a
}

// Apply gives the character an order and adds the action of the skill to the plan, or does nothing.
func (a ZoneLayerCharacterSkillCastAction) Apply(
	_ *sim.Context, s *zonelayerstate.State, _ *sim.ActionRegistry[*zonelayerstate.State],
	p *sim.Plan[*zonelayerstate.State],
) {
	caster, found := s.CharacterByID(a.CharacterID)
	if !found || caster.Health() <= 0 {
		return
	}
	owned, owns := caster.SkillByID(a.SkillID)
	if !owns {
		return
	}
	casting, works := owned.(zoneLayerCasting)
	if _, hasBody := s.CharacterEntityByCharacterID(a.CharacterID); !hasBody || !works {
		return
	}
	s.GiveOrder(a.CharacterID)
	p.Append(casting.ZoneLayerAction(CastContext{CasterID: a.CharacterID, TargetID: a.TargetID}))
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterSkillCastAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
	w.Uvarint(uint64(a.TargetID))
	w.Uvarint(uint64(a.SkillID))
}
