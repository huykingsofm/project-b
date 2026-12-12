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
// the normal attack included. It does nothing more than add the action of the skill in the
// zonelayer (skillDefinition.zoneLayerAction) to the plan: what the skill does is the business of
// that action, which also decides what it does to the activities of the character (a skill breaks
// a walk: beginCharacterSkill). It does nothing when the character is dead, is not in the
// zonelayer, does not own the skill, owns one that is not cast (a passive skill), or aims at a
// townsfolk, which nobody fights, and then tells
// a cast with a number that it made nothing; otherwise the action of the skill tells it.
type ZoneLayerCharacterSkillCastAction struct {
	CharacterID       state.CharacterID
	SkillID           state.SkillID
	TargetCharacterID state.CharacterID
	TargetPoint       state.Vec
	Seq               uint32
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

// Apply adds the action of the skill to the plan, or does nothing.
func (action ZoneLayerCharacterSkillCastAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	caster, found := zoneLayerState.CharacterByID(action.CharacterID)
	_, owns := caster.SkillByID(action.SkillID)
	_, hasBody := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	target, _ := zoneLayerState.CharacterByID(action.TargetCharacterID)
	if !found || caster.Health() <= 0 || !owns || !SkillCastable(action.SkillID) || !hasBody ||
		target.Species() == state.SpeciesTownsfolk {
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
		return
	}
	plan.Append(
		skillDefinitionsByID[action.SkillID].zoneLayerAction(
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
