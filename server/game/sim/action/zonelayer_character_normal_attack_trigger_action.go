package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// normalAttackDamage is 1 for now. Later it will come from the attack of the attacker and the
// defence of the target.
const normalAttackDamage = 1

var (
	// the cooldown of the normal attack, in milliseconds; a zone has ticks of its own, and the
	// world file is refused when the cooldown is not a whole number of them. The clients are told
	// it, to show the cooldown.
	zoneLayerCharacterNormalAttackTriggerActionCooldown = config.NewVar[int](
		"zonelayer.normal_attack.cooldown_ms", config.Range(1, 600_000), config.Public,
	)
	// the range of the normal attack, in units, from the middle of the attacker to the nearest unit
	// of the body of the target; the clients are told it, to act at once
	zoneLayerCharacterNormalAttackTriggerActionRange = config.NewVar[int](
		"zonelayer.normal_attack.range", config.Range(1, 32000), config.Public,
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
	reach := int64(zoneLayerCharacterNormalAttackTriggerActionRange.Get(r.Config()))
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
			SourceID: source.ID(), VictimID: victim.ID(), Amount: normalAttackDamage,
		},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterNormalAttackTriggerAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
	w.Uvarint(uint64(a.TargetID))
}

// zoneLayerCharacterNormalAttackReach is how far the normal attack reaches, in units, from the
// middle of the attacker to the nearest unit of the body of the target.
func zoneLayerCharacterNormalAttackReach(r *sim.ActionRegistry[*zonelayerstate.State]) int32 {
	return int32(zoneLayerCharacterNormalAttackTriggerActionRange.Get(r.Config()))
}

// zoneLayerCharacterCanNormalAttack says whether the character can hit the target with the normal
// attack now: the target is within reach and the attack is not on its cooldown. Every character has
// the normal attack; the skills that a character has are to be a table, and this is the one
// place that reads it for what a character does by itself.
func zoneLayerCharacterCanNormalAttack(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	attackerID, targetID state.CharacterID,
) bool {
	source, ok := s.CharacterEntityByCharacterID(attackerID)
	victim, found := s.CharacterEntityByCharacterID(targetID)
	if !ok || !found {
		return false
	}
	reach := int64(zoneLayerCharacterNormalAttackReach(r))
	if victim.BoundingBox().DistanceSquaredFrom(source.Position()) > reach*reach {
		return false
	}
	key := ZoneLayerCharacterNormalAttackTriggerActionCooldownKey
	return s.CooldownUntil(attackerID, key) <= c.Tick
}
