package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterNormalAttackTriggerAction is the normal attack: a character hitting a target,
// another character of the zonelayer, with the normal attack skill that it owns, which it reads
// when it runs. It does nothing when the character does not own the skill, when the target is not
// in the zonelayer or has no health, and when the skill is not ready. When the target is out of
// range it tells the attack as a miss, which costs no cooldown. The hit itself is the smallest unit
// of an attack, a ZoneLayerCharacterDamageAction that it adds to the plan behind itself, so
// effects see the hit before it lands. It keeps the skill with the tick at which it is ready
// again.
type ZoneLayerCharacterNormalAttackTriggerAction struct {
	CharacterID state.CharacterID
	TargetID    state.CharacterID // the character it hits
	Seq         uint32            // the number of the cast, told once what became of it
}

// decodeZoneLayerCharacterNormalAttackTriggerAction reads what Encode wrote.
func decodeZoneLayerCharacterNormalAttackTriggerAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterNormalAttackTriggerAction, error) {
	action := ZoneLayerCharacterNormalAttackTriggerAction{
		CharacterID: reader.Uint[state.CharacterID](),
		TargetID:    reader.Uint[state.CharacterID](),
		Seq:         reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterNormalAttackTriggerAction) ID() sim.ActionID {
	return ZoneLayerCharacterNormalAttackTriggerActionID
}

func (action ZoneLayerCharacterNormalAttackTriggerAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterNormalAttackTriggerAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (
	action ZoneLayerCharacterNormalAttackTriggerAction,
) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply hits the target and keeps the skill, or does nothing, and tells the cast that it made
// nothing.
func (action ZoneLayerCharacterNormalAttackTriggerAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	action.hit(context, zoneLayerState, plan)
	resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterNormalAttackTriggerAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.TargetID))
	writer.Uvarint(uint64(action.Seq))
}

// hit hits the target and keeps the skill, or does nothing.
func (action ZoneLayerCharacterNormalAttackTriggerAction) hit(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	plan *sim.Plan[*zonelayerstate.State],
) {
	caster, found := zoneLayerState.CharacterByID(action.CharacterID)
	owned, owns := caster.SkillByID(NormalAttackSkillID)
	attack, isNormalAttack := owned.(NormalAttackSkill)
	source, hasSource := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	victim, hasVictim := zoneLayerState.CharacterEntityByCharacterID(action.TargetID)
	target, isCharacter := zoneLayerState.CharacterByID(action.TargetID)
	if !found || !owns || !isNormalAttack || !hasSource || !hasVictim || !isCharacter ||
		target.Health() <= 0 {
		return
	}
	reach := int64(attack.rangeUnits)
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		// the attack is told all the same, as a miss that costs no cooldown
		zoneLayerState.StartEntityAttack(source.ID(), victim.ID(), false, false)
		return
	}
	if attack.readyAtTick > context.Tick {
		return
	}
	zoneLayerState.StartEntityAttack(source.ID(), victim.ID(), true, true)
	zoneLayerState.SetCharacterSkill(
		action.CharacterID, attack.readyAfter(context.Tick, zoneLayerState.TickLengthMs()),
	)
	plan.Append(ZoneLayerCharacterDamageAction{
		CasterCharacterID: action.CharacterID, TargetCharacterID: action.TargetID,
		SkillID: NormalAttackSkillID, Kind: PhysicalDamage,
		DamageScaleBasisPoints: attack.damageScaleBasisPoints,
	})
}

// zoneLayerSkillReach and zoneLayerSkillReadiness are what the auto mode reads of a skill that it
// uses: how far it reaches and when it is ready.
type (
	zoneLayerSkillReach interface{ RangeUnits() int32 }

	zoneLayerSkillReadiness interface{ ReadyAtTick() uint64 }
)

// zoneLayerCharacterSkillReachOf is how far the skill of the character reaches, in units, from the
// middle of the character to the nearest unit of the body of the target, and false when the
// character does not own the skill or the skill has no reach.
func zoneLayerCharacterSkillReachOf(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, skillID state.SkillID,
) (int32, bool) {
	character, found := zoneLayerState.CharacterByID(characterID)
	if !found {
		return 0, false
	}
	owned, owns := character.SkillByID(skillID)
	if !owns {
		return 0, false
	}
	reaching, hasReach := owned.(zoneLayerSkillReach)
	if !hasReach {
		return 0, false
	}
	return reaching.RangeUnits(), true
}

// zoneLayerCharacterCanCast says whether the character can use the skill on the target now: it owns
// the skill, the target is within reach of it, and the skill is ready. It is the one place that
// reads a skill for what a character does by itself.
func zoneLayerCharacterCanCast(
	context *sim.Context, zoneLayerState *zonelayerstate.State, attackerID,
	targetID state.CharacterID,
	skillID state.SkillID,
) bool {
	source, ok := zoneLayerState.CharacterEntityByCharacterID(attackerID)
	victim, found := zoneLayerState.CharacterEntityByCharacterID(targetID)
	reachUnits, owns := zoneLayerCharacterSkillReachOf(zoneLayerState, attackerID, skillID)
	if !ok || !found || !owns {
		return false
	}
	reach := int64(reachUnits)
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		return false
	}
	character, _ := zoneLayerState.CharacterByID(attackerID)
	owned, _ := character.SkillByID(skillID)
	ready, hasReadiness := owned.(zoneLayerSkillReadiness)
	return !hasReadiness || ready.ReadyAtTick() <= context.Tick
}
