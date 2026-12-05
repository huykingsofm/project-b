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

func decodeNormalAttackSkill(reader *binary.Reader) (state.Skill, error) {
	action := NormalAttackSkill{
		rangeUnits: reader.Int[int32](), damageScaleBasisPoints: reader.Int[int32](),
		cooldownMilliseconds: reader.Int[int32](), readyAtTick: reader.Uvarint(),
	}
	return action, reader.Err()
}

func (NormalAttackSkill) ID() state.SkillID { return NormalAttackSkillID }

// Castable is true: a character casts the attack on a target.
func (NormalAttackSkill) Castable() bool { return true }

// RangeUnits is how far the attack reaches, from the middle of the caster to the nearest unit of
// the body of the target.
func (skill NormalAttackSkill) RangeUnits() int32 { return skill.rangeUnits }

// CooldownMilliseconds is how long after a hit the attack cannot be used.
func (skill NormalAttackSkill) CooldownMilliseconds() int32 { return skill.cooldownMilliseconds }

// ReadyAtTick is the first tick at which the attack can be used.
func (skill NormalAttackSkill) ReadyAtTick() uint64 { return skill.readyAtTick }

// WithReadyAtTick is the attack ready again at the tick.
func (skill NormalAttackSkill) WithReadyAtTick(tick uint64) state.Skill {
	skill.readyAtTick = tick
	return skill
}

// ZoneLayerAction is the action that the skill adds to a zonelayer: the attack itself.
func (skill NormalAttackSkill) ZoneLayerAction(
	castContext CastContext,
) sim.Action[*zonelayerstate.State] {
	return ZoneLayerCharacterNormalAttackTriggerAction{
		CharacterID: castContext.CasterID, TargetID: castContext.TargetCharacterID,
		Seq: castContext.Seq,
	}
}

// Clone returns the skill itself: it holds only values.
func (skill NormalAttackSkill) Clone() state.Skill { return skill }

// Encode writes the fields of the skill.
func (skill NormalAttackSkill) Encode(writer *binary.Writer) {
	writer.Varint(int64(skill.rangeUnits))
	writer.Varint(int64(skill.damageScaleBasisPoints))
	writer.Varint(int64(skill.cooldownMilliseconds))
	writer.Uvarint(skill.readyAtTick)
}

// Hash adds the fields of the skill to the hash.
func (skill NormalAttackSkill) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(uint32(skill.rangeUnits)))
	hasher.U64(uint64(uint32(skill.damageScaleBasisPoints)))
	hasher.U64(uint64(uint32(skill.cooldownMilliseconds)))
	hasher.U64(skill.readyAtTick)
}

// readyAfter is the skill as it is after a hit at the tick, in a zonelayer whose tick is
// tickLengthMilliseconds long: ready again after the cooldown, in ticks, rounded up.
func (skill NormalAttackSkill) readyAfter(
	tick uint64, tickLengthMilliseconds int64,
) NormalAttackSkill {
	tickLength := max(tickLengthMilliseconds, 1)
	cooldownTicks := (int64(skill.cooldownMilliseconds) + tickLength - 1) / tickLength
	skill.readyAtTick = tick + uint64(max(cooldownTicks, 0))
	return skill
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
