package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterNormalAttackTriggerAction is the normal attack: a character hitting a target,
// another character of the zonelayer, with the normal attack skill that it owns, which it reads
// when it runs. It first asks what the character does (beginCharacterSkill): an activity that keeps
// it busy refuses the attack, and the player is told; else the activities that a skill breaks end
// (a walk). It does nothing when the character does not own the skill, when the target is not
// in the zonelayer or has no health, and when the skill is not ready. When the target is out of
// range it tells the attack as a miss, which costs no cooldown and breaks no activity. The hit
// itself is the smallest unit of an attack, a ZoneLayerCharacterDamageAction that it adds to the
// plan behind itself, so effects see the hit before it lands. It keeps the skill with the tick at
// which it is ready again.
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
// nothing, or that an activity refused it.
func (action ZoneLayerCharacterNormalAttackTriggerAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	configuration := registry.Config()
	if _, found := zoneLayerState.CharacterByID(action.CharacterID); found {
		if action.outOfReach(configuration, zoneLayerState) {
			// a miss breaks nothing: a character that walks to the target goes on
			if busy, isBusy := characterActivityTagged(
				zoneLayerState, action.CharacterID, ActivityTagBusy,
			); isBusy {
				refuseCharacterCommand(
					zoneLayerState, action.CharacterID, action.Seq, busy.Activity.Kind(),
				)
				return
			}
			action.hit(context, configuration, zoneLayerState, plan)
			resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
			return
		}
		if refusedBy := beginCharacterSkill(
			context, configuration, zoneLayerState, action.CharacterID,
		); refusedBy != 0 {
			refuseCharacterCommand(zoneLayerState, action.CharacterID, action.Seq, refusedBy)
			return
		}
	}
	action.hit(context, configuration, zoneLayerState, plan)
	resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterNormalAttackTriggerAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.TargetID))
	writer.Uvarint(uint64(action.Seq))
}

// outOfReach says whether the attacker cannot reach the target from where it is.
func (action ZoneLayerCharacterNormalAttackTriggerAction) outOfReach(
	configuration config.ReadOnlySnapshot, zoneLayerState *zonelayerstate.State,
) bool {
	caster, found := zoneLayerState.CharacterByID(action.CharacterID)
	source, hasSource := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	victim, hasVictim := zoneLayerState.CharacterEntityByCharacterID(action.TargetID)
	if !found || !hasSource || !hasVictim {
		return false
	}
	reach := int64(normalAttackRangeUnits(configuration, caster))
	return victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach
}

// hit hits the target and keeps the skill, or does nothing.
func (action ZoneLayerCharacterNormalAttackTriggerAction) hit(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, plan *sim.Plan[*zonelayerstate.State],
) {
	caster, found := zoneLayerState.CharacterByID(action.CharacterID)
	skill, owns := caster.SkillByID(NormalAttackSkillID)
	source, hasSource := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	victim, hasVictim := zoneLayerState.CharacterEntityByCharacterID(action.TargetID)
	target, isCharacter := zoneLayerState.CharacterByID(action.TargetID)
	if !found || !owns || !hasSource || !hasVictim || !isCharacter || target.Health() <= 0 {
		return
	}
	reach := int64(normalAttackRangeUnits(configuration, caster))
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		// the attack is told all the same, as a miss that costs no cooldown
		zoneLayerState.StartEntityAttack(source.ID(), victim.ID(), false)
		return
	}
	if skill.ReadyAtTick > context.Tick {
		return
	}
	zoneLayerState.StartEntityAttack(source.ID(), victim.ID(), true)
	zoneLayerState.SetCharacterSkill(action.CharacterID, skillReadyAfter(
		skill, normalAttackSkillDefinition.cooldownMilliseconds(configuration, caster),
		context.Tick, zoneLayerState.TickMs(),
	))
	plan.Append(ZoneLayerCharacterDamageAction{
		CasterCharacterID: action.CharacterID, TargetCharacterID: action.TargetID,
		SkillID: NormalAttackSkillID, Kind: PhysicalDamage,
		DamageScaleBasisPoints: normalAttackDamageScaleBasisPoints.Get(configuration),
	})
}

// zoneLayerCharacterSkillReachOf is how far the skill of the character reaches, in units, from the
// middle of the character to the nearest unit of the body of the target (the formula of the range
// of the skill), and false when the character does not own the skill or the skill has no reach.
func zoneLayerCharacterSkillReachOf(
	configuration config.ReadOnlySnapshot, zoneLayerState *zonelayerstate.State,
	characterID state.CharacterID, skillID state.SkillID,
) (int32, bool) {
	character, found := zoneLayerState.CharacterByID(characterID)
	_, owns := character.SkillByID(skillID)
	rangeUnits := skillDefinitionsByID[skillID].rangeUnits
	if !found || !owns || rangeUnits == nil {
		return 0, false
	}
	return rangeUnits(configuration, character), true
}

// zoneLayerCharacterCanCast says whether the character can use the skill on the target now: it owns
// the skill, the target is within reach of it, and the skill is ready. It is the one place that
// reads a skill for what a character does by itself.
func zoneLayerCharacterCanCast(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, attackerID, targetID state.CharacterID,
	skillID state.SkillID,
) bool {
	source, ok := zoneLayerState.CharacterEntityByCharacterID(attackerID)
	victim, found := zoneLayerState.CharacterEntityByCharacterID(targetID)
	reachUnits, owns := zoneLayerCharacterSkillReachOf(
		configuration, zoneLayerState, attackerID, skillID,
	)
	if !ok || !found || !owns {
		return false
	}
	reach := int64(reachUnits)
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		return false
	}
	character, _ := zoneLayerState.CharacterByID(attackerID)
	skill, _ := character.SkillByID(skillID)
	return skill.ReadyAtTick <= context.Tick
}
