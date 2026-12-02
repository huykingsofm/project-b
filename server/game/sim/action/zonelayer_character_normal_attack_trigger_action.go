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
}

// decodeZoneLayerCharacterNormalAttackTriggerAction reads what Encode wrote.
func decodeZoneLayerCharacterNormalAttackTriggerAction(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterNormalAttackTriggerAction, error) {
	a := ZoneLayerCharacterNormalAttackTriggerAction{
		CharacterID: r.Uint[state.CharacterID](),
		TargetID:    r.Uint[state.CharacterID](),
	}
	return a, r.Err()
}

func (a ZoneLayerCharacterNormalAttackTriggerAction) ID() sim.ActionID {
	return ZoneLayerCharacterNormalAttackTriggerActionID
}

func (a ZoneLayerCharacterNormalAttackTriggerAction) Priority() int16 { return PriorityIntent }

func (a ZoneLayerCharacterNormalAttackTriggerAction) Actor() any { return a.CharacterID }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerCharacterNormalAttackTriggerAction) Clone() sim.Action[*zonelayerstate.State] {
	return a
}

// Apply hits the target and keeps the skill, or does nothing.
func (a ZoneLayerCharacterNormalAttackTriggerAction) Apply(
	c *sim.Context, s *zonelayerstate.State, _ *sim.ActionRegistry[*zonelayerstate.State],
	p *sim.Plan[*zonelayerstate.State],
) {
	caster, found := s.CharacterByID(a.CharacterID)
	owned, owns := caster.SkillByID(NormalAttackSkillID)
	attack, isNormalAttack := owned.(NormalAttackSkill)
	source, hasSource := s.CharacterEntityByCharacterID(a.CharacterID)
	victim, hasVictim := s.CharacterEntityByCharacterID(a.TargetID)
	target, isCharacter := s.CharacterByID(a.TargetID)
	if !found || !owns || !isNormalAttack || !hasSource || !hasVictim || !isCharacter ||
		target.Health() <= 0 {
		return
	}
	reach := int64(attack.rangeUnits)
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		// the attack is told all the same, as a miss that costs no cooldown
		s.StartEntityAttack(source.ID(), victim.ID(), false, false)
		return
	}
	if attack.readyAtTick > c.Tick {
		return
	}
	s.StartEntityAttack(source.ID(), victim.ID(), true, true)
	s.SetCharacterSkill(a.CharacterID, attack.readyAfter(c.Tick, s.TickLengthMs()))
	p.Append(ZoneLayerCharacterDamageAction{
		CasterCharacterID: a.CharacterID, TargetCharacterID: a.TargetID,
		DamageScaleBasisPoints: attack.damageScaleBasisPoints,
	})
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterNormalAttackTriggerAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
	w.Uvarint(uint64(a.TargetID))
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
	s *zonelayerstate.State, characterID state.CharacterID, skillID state.SkillID,
) (int32, bool) {
	character, found := s.CharacterByID(characterID)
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
// reads the skills for what a character does by itself.
func zoneLayerCharacterCanCast(
	c *sim.Context, s *zonelayerstate.State, attackerID, targetID state.CharacterID,
	skillID state.SkillID,
) bool {
	source, ok := s.CharacterEntityByCharacterID(attackerID)
	victim, found := s.CharacterEntityByCharacterID(targetID)
	reachUnits, owns := zoneLayerCharacterSkillReachOf(s, attackerID, skillID)
	if !ok || !found || !owns {
		return false
	}
	reach := int64(reachUnits)
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		return false
	}
	character, _ := s.CharacterByID(attackerID)
	owned, _ := character.SkillByID(skillID)
	ready, hasReadiness := owned.(zoneLayerSkillReadiness)
	return !hasReadiness || ready.ReadyAtTick() <= c.Tick
}
