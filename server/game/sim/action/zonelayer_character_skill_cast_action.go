package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSkillCastAction is a character casting a skill that it owns on a target:
// another character of the zonelayer (TargetCharacterID), or a point (TargetPoint) for a skill that
// is aimed at a place; the skill reads the one it is for. Every skill that is cast goes through it,
// the normal attack included. It is an order, so it replaces the move that the character is on. It
// does nothing more than ask the skill for its actions in the zonelayer (zoneLayerCasting) and add
// them to the plan: what the skill does is the business of those actions. It does nothing when the
// character is dead, is not in the zonelayer, does not own the skill, or owns one that is not cast
// (a passive skill) or has no action in a zonelayer, and then tells a cast with a number that it
// made nothing; otherwise the action of the skill tells it. A skill that also works in another
// scope has a method for that scope and a cast of its own there (R0).
type ZoneLayerCharacterSkillCastAction struct {
	CharacterID       state.CharacterID
	SkillID           state.SkillID
	TargetCharacterID state.CharacterID
	TargetPoint       state.Vec
	Seq               uint32
}

// zoneLayerCasting is a skill that works in a zonelayer: the action that it adds there.
type zoneLayerCasting interface {
	ZoneLayerAction(CastContext) sim.Action[*zonelayerstate.State]
}

// decodeZoneLayerCharacterSkillCastAction reads what Encode wrote.
func decodeZoneLayerCharacterSkillCastAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterSkillCastAction, error) {
	action := ZoneLayerCharacterSkillCastAction{
		CharacterID:       reader.Uint[state.CharacterID](),
		SkillID:           reader.Uint[state.SkillID](),
		TargetCharacterID: reader.Uint[state.CharacterID](),
		TargetPoint:       state.DecodeVec(reader, version),
		Seq:               reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterSkillCastAction) ID() sim.ActionID {
	return ZoneLayerCharacterSkillCastActionID
}

func (action ZoneLayerCharacterSkillCastAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterSkillCastAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterSkillCastAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply gives the character an order and adds the action of the skill to the plan, or does nothing.
func (action ZoneLayerCharacterSkillCastAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	caster, found := zoneLayerState.CharacterByID(action.CharacterID)
	owned, owns := caster.SkillByID(action.SkillID)
	casting, works := owned.(zoneLayerCasting)
	_, hasBody := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !found || caster.Health() <= 0 || !owns || !owned.Castable() || !works || !hasBody {
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
		return
	}
	zoneLayerState.GiveOrder(action.CharacterID)
	plan.Append(
		casting.ZoneLayerAction(
			CastContext{
				CasterID: action.CharacterID, TargetCharacterID: action.TargetCharacterID,
				TargetPoint: action.TargetPoint, Seq: action.Seq,
			},
		),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterSkillCastAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.SkillID))
	writer.Uvarint(uint64(action.TargetCharacterID))
	action.TargetPoint.Encode(writer)
	writer.Uvarint(uint64(action.Seq))
}
