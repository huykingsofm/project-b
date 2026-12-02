package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

var (
	// the cooldown of the normal attack, in milliseconds; a zone has ticks of its own, and the
	// world file is refused when the cooldown is not a whole number of them. The clients are told
	// it, to show the cooldown.
	zoneLayerCharacterNormalAttackTriggerActionCooldown = config.NewVar[int](
		"zonelayer.normal_attack.cooldown_ms", config.Range(1, 600_000), config.Public,
	)
)

// ZoneLayerCharacterNormalAttackTriggerAction is the normal attack: a character hitting a target,
// another character of the zonelayer. It is an order, so it replaces the move that the character
// is on. It does nothing more when the target is not in the zonelayer or has no health, when it is
// out of range, and when the character is still on the cooldown of the attack. The hit itself is
// the smallest unit of an attack, a ZoneLayerCharacterDamageAction that it adds to the plan behind
// itself, so effects see the hit before it lands.
type ZoneLayerCharacterNormalAttackTriggerAction struct {
	CharacterID state.CharacterID
	TargetID    state.CharacterID // the character it hits
}

// decodeZoneLayerCharacterNormalAttackTriggerAction reads what Encode wrote.
func decodeZoneLayerCharacterNormalAttackTriggerAction(
	r *binary.Reader, version codec.Version,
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

// Apply sets the cooldown and adds the hit to the plan, or does nothing.
func (a ZoneLayerCharacterNormalAttackTriggerAction) Apply(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	p *sim.Plan[*zonelayerstate.State],
) {
	ch, ok := s.CharacterByID(a.CharacterID)
	if !ok || ch.Health() <= 0 {
		return
	}
	skill, owns := ch.SkillByID(state.NormalAttackSkillID)
	if !owns {
		return
	}
	source, ok := s.CharacterEntityByCharacterID(a.CharacterID)
	if !ok {
		return
	}
	s.GiveOrder(a.CharacterID)
	victim, ok := s.CharacterEntityByCharacterID(a.TargetID)
	if !ok {
		return
	}
	if target, _ := s.CharacterByID(a.TargetID); target.Health() <= 0 {
		return
	}
	reach := int64(skill.RangeUnits)
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		// the attack is told all the same, as a miss that costs no cooldown
		s.StartEntityAttack(source.ID(), victim.ID(), false, false)
		return
	}
	if s.CooldownUntil(
		a.CharacterID, ZoneLayerCharacterNormalAttackTriggerActionCooldownKey,
	) > c.Tick {
		return
	}
	s.StartEntityAttack(source.ID(), victim.ID(), true, true)
	s.SetCooldown(
		a.CharacterID,
		ZoneLayerCharacterNormalAttackTriggerActionCooldownKey,
		c.Tick+uint64(
			zoneLayerCharacterNormalAttackTriggerActionCooldown.Get(r.Config()),
		)/uint64(s.TickLengthMs()),
	)
	p.Append(
		ZoneLayerCharacterDamageAction{
			CasterCharacterID: a.CharacterID, TargetCharacterID: a.TargetID,
			SkillID: state.NormalAttackSkillID,
		},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterNormalAttackTriggerAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
	w.Uvarint(uint64(a.TargetID))
}

// zoneLayerCharacterNormalAttackReachOf is how far the normal attack of the character reaches, in
// units, from the middle of the character to the nearest unit of the body of the target, and false
// when the character does not own the normal attack.
func zoneLayerCharacterNormalAttackReachOf(
	s *zonelayerstate.State, characterID state.CharacterID,
) (int32, bool) {
	character, found := s.CharacterByID(characterID)
	if !found {
		return 0, false
	}
	skill, owns := character.SkillByID(state.NormalAttackSkillID)
	return skill.RangeUnits, owns
}

// zoneLayerCharacterCanNormalAttack says whether the character can hit the target with the normal
// attack now: it owns the skill, the target is within reach and the attack is not on its cooldown.
// The skills that a character owns are a table, and this is the one place that reads it for what a
// character does by itself.
func zoneLayerCharacterCanNormalAttack(
	c *sim.Context, s *zonelayerstate.State, attackerID, targetID state.CharacterID,
) bool {
	source, ok := s.CharacterEntityByCharacterID(attackerID)
	victim, found := s.CharacterEntityByCharacterID(targetID)
	reachUnits, owns := zoneLayerCharacterNormalAttackReachOf(s, attackerID)
	if !ok || !found || !owns {
		return false
	}
	reach := int64(reachUnits)
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		return false
	}
	key := ZoneLayerCharacterNormalAttackTriggerActionCooldownKey
	return s.CooldownUntil(attackerID, key) <= c.Tick
}
