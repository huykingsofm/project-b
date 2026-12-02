package action

import (
	"strconv"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// The numbers that the normal attack has when the configuration gives none, and are logged when
// they are used.
const (
	defaultNormalAttackRangeUnits             int32 = 64
	defaultNormalAttackDamageScaleBasisPoints int32 = 10_000
	defaultNormalAttackCooldownMilliseconds   int32 = 1_000
)

const normalAttackSkillName = "normal_attack"

// NormalAttackSkill is hitting one character: it reaches RangeUnits, deals the scale of the attack
// of the caster, and cannot be used again for the cooldown. A value (R13); the action that uses it
// is ZoneLayerCharacterNormalAttackTriggerAction, which keeps the tick at which it is ready again.
type NormalAttackSkill struct {
	rangeUnits             int32
	damageScaleBasisPoints int32
	cooldownMilliseconds   int32
	readyAtTick            uint64
}

// NewNormalAttackSkill makes a normal attack that can be used at once.
func NewNormalAttackSkill(
	rangeUnits, damageScaleBasisPoints, cooldownMilliseconds int32,
) NormalAttackSkill {
	return NormalAttackSkill{
		rangeUnits: rangeUnits, damageScaleBasisPoints: damageScaleBasisPoints,
		cooldownMilliseconds: cooldownMilliseconds,
	}
}

func newNormalAttackSkillFromConfiguration(
	prefix string, configuration config.ReadOnlySnapshot,
) state.Skill {
	number := func(field string, fallback int32) int32 {
		return config.Lazy(configuration, prefix+field, parseSkillNumber, fallback)
	}
	return NewNormalAttackSkill(
		number("range_units", defaultNormalAttackRangeUnits),
		number("damage_scale_basis_points", defaultNormalAttackDamageScaleBasisPoints),
		number("cooldown_milliseconds", defaultNormalAttackCooldownMilliseconds),
	)
}

func decodeNormalAttackSkill(r *binary.Reader) (state.Skill, error) {
	a := NormalAttackSkill{
		rangeUnits: r.Int[int32](), damageScaleBasisPoints: r.Int[int32](),
		cooldownMilliseconds: r.Int[int32](), readyAtTick: r.Uvarint(),
	}
	return a, r.Err()
}

func (NormalAttackSkill) ID() state.SkillID { return NormalAttackSkillID }

// RangeUnits is how far the attack reaches, from the middle of the caster to the nearest unit of
// the body of the target.
func (a NormalAttackSkill) RangeUnits() int32 { return a.rangeUnits }

// CooldownMilliseconds is how long after a hit the attack cannot be used.
func (a NormalAttackSkill) CooldownMilliseconds() int32 { return a.cooldownMilliseconds }

// ReadyAtTick is the first tick at which the attack can be used.
func (a NormalAttackSkill) ReadyAtTick() uint64 { return a.readyAtTick }

// ZoneLayerAction is the action that the skill adds to a zonelayer: the attack itself.
func (a NormalAttackSkill) ZoneLayerAction(c CastContext) sim.Action[*zonelayerstate.State] {
	return ZoneLayerCharacterNormalAttackTriggerAction{
		CharacterID: c.CasterID, TargetID: c.TargetID,
	}
}

// Clone returns the skill itself: it holds only values.
func (a NormalAttackSkill) Clone() state.Skill { return a }

// Encode writes the fields of the skill.
func (a NormalAttackSkill) Encode(w *binary.Writer) {
	w.Varint(int64(a.rangeUnits))
	w.Varint(int64(a.damageScaleBasisPoints))
	w.Varint(int64(a.cooldownMilliseconds))
	w.Uvarint(a.readyAtTick)
}

// Hash adds the fields of the skill to the hash.
func (a NormalAttackSkill) Hash(h *sim.Hasher) {
	h.U64(uint64(uint32(a.rangeUnits)))
	h.U64(uint64(uint32(a.damageScaleBasisPoints)))
	h.U64(uint64(uint32(a.cooldownMilliseconds)))
	h.U64(a.readyAtTick)
}

// readyAfter is the skill as it is after a hit at the tick, in a zonelayer whose tick is
// tickLengthMilliseconds long: ready again after the cooldown, in ticks, rounded up.
func (a NormalAttackSkill) readyAfter(tick uint64, tickLengthMilliseconds int64) NormalAttackSkill {
	tickLength := max(tickLengthMilliseconds, 1)
	cooldownTicks := (int64(a.cooldownMilliseconds) + tickLength - 1) / tickLength
	a.readyAtTick = tick + uint64(max(cooldownTicks, 0))
	return a
}

func parseSkillNumber(text string) (int32, error) {
	number, err := strconv.ParseInt(text, 10, 32)
	if err != nil {
		return 0, err
	}
	if number < 0 {
		return 0, strconv.ErrRange
	}
	return int32(number), nil
}
