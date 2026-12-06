package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// The numbers that dragon flight has when the configuration gives none, and are logged when they
// are used: sample content (R2), from the art of the effect.
const (
	defaultDragonFlightRangeUnits             int32 = 443
	defaultDragonFlightStartUnits             int32 = 42
	defaultDragonFlightRadiusUnits            int32 = 42
	defaultDragonFlightSpeedPerSecond         int32 = 406
	defaultDragonFlightDamageScaleBasisPoints int32 = 15_000
	defaultDragonFlightCooldownMilliseconds   int32 = 3_000
)

const dragonFlightSkillName = "dragon_flight"

// DragonFlightSkill is a projectile cast at a point: it starts StartUnits from the caster on the
// line toward the point and flies SpeedPerSecond until it is RangeUnits from where the caster
// stood, through every character that it passes, each of which it hits once with magic damage of
// the scale. It cannot be cast again for the cooldown. A value (R13); the action that uses it is
// ZoneLayerCharacterDragonFlightTriggerAction, which keeps the tick at which it is ready again.
type DragonFlightSkill struct {
	rangeUnits, startUnits, radiusUnits, speedPerSecond int32
	damageScaleBasisPoints, cooldownMilliseconds        int32
	readyAtTick                                         uint64
}

func newDragonFlightSkillFromConfiguration(
	prefix string, configuration config.ReadOnlySnapshot,
) state.Skill {
	number := func(field string, fallback int32) int32 {
		return config.Lazy(configuration, prefix+field, parseSkillNumber, fallback)
	}
	return DragonFlightSkill{
		rangeUnits:     number("range_units", defaultDragonFlightRangeUnits),
		startUnits:     number("start_units", defaultDragonFlightStartUnits),
		radiusUnits:    number("radius_units", defaultDragonFlightRadiusUnits),
		speedPerSecond: number("speed_per_second", defaultDragonFlightSpeedPerSecond),
		damageScaleBasisPoints: number(
			"damage_scale_basis_points", defaultDragonFlightDamageScaleBasisPoints,
		),
		cooldownMilliseconds: number(
			"cooldown_milliseconds", defaultDragonFlightCooldownMilliseconds,
		),
	}
}

func decodeDragonFlightSkill(reader *binary.Reader) (state.Skill, error) {
	skill := DragonFlightSkill{
		rangeUnits: reader.Int[int32](), startUnits: reader.Int[int32](),
		radiusUnits: reader.Int[int32](), speedPerSecond: reader.Int[int32](),
		damageScaleBasisPoints: reader.Int[int32](), cooldownMilliseconds: reader.Int[int32](),
		readyAtTick: reader.Uvarint(),
	}
	return skill, reader.Err()
}

func (DragonFlightSkill) ID() state.SkillID { return DragonFlightSkillID }

// Castable is true: a character casts it at a point.
func (DragonFlightSkill) Castable() bool { return true }

// RangeUnits is how far from the caster the projectile flies.
func (skill DragonFlightSkill) RangeUnits() int32 { return skill.rangeUnits }

// ProjectileStartUnits is how far from the caster the projectile starts.
func (skill DragonFlightSkill) ProjectileStartUnits() int32 { return skill.startUnits }

// ProjectileSpeedPerSecond is how many units the projectile flies in a second.
func (skill DragonFlightSkill) ProjectileSpeedPerSecond() int32 { return skill.speedPerSecond }

// Area is what it hits: the band that the projectile flies along, from where it starts to its
// range, as wide as it reaches on each side.
func (skill DragonFlightSkill) Area() state.SkillArea {
	return state.SkillArea{
		Shape: state.SkillAreaLine, StartUnits: skill.startUnits, EndUnits: skill.rangeUnits,
		RadiusUnits: skill.radiusUnits,
	}
}

// CooldownMilliseconds is how long after a cast it cannot be cast again.
func (skill DragonFlightSkill) CooldownMilliseconds() int32 { return skill.cooldownMilliseconds }

// ReadyAtTick is the first tick at which it can be cast.
func (skill DragonFlightSkill) ReadyAtTick() uint64 { return skill.readyAtTick }

// WithReadyAtTick is the skill ready again at the tick.
func (skill DragonFlightSkill) WithReadyAtTick(tick uint64) state.Skill {
	skill.readyAtTick = tick
	return skill
}

// ZoneLayerAction is the action that the skill adds to a zonelayer: the throw.
func (skill DragonFlightSkill) ZoneLayerAction(
	castContext CastContext,
) sim.Action[*zonelayerstate.State] {
	return ZoneLayerCharacterDragonFlightTriggerAction{
		CharacterID: castContext.CasterID, TargetPoint: castContext.TargetPoint,
		Seq: castContext.Seq,
	}
}

// Clone returns the skill itself: it holds only values.
func (skill DragonFlightSkill) Clone() state.Skill { return skill }

// Encode writes the fields of the skill.
func (skill DragonFlightSkill) Encode(writer *binary.Writer) {
	writer.Varint(int64(skill.rangeUnits))
	writer.Varint(int64(skill.startUnits))
	writer.Varint(int64(skill.radiusUnits))
	writer.Varint(int64(skill.speedPerSecond))
	writer.Varint(int64(skill.damageScaleBasisPoints))
	writer.Varint(int64(skill.cooldownMilliseconds))
	writer.Uvarint(skill.readyAtTick)
}

// Hash adds the fields of the skill to the hash.
func (skill DragonFlightSkill) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(uint32(skill.rangeUnits)))
	hasher.U64(uint64(uint32(skill.startUnits)))
	hasher.U64(uint64(uint32(skill.radiusUnits)))
	hasher.U64(uint64(uint32(skill.speedPerSecond)))
	hasher.U64(uint64(uint32(skill.damageScaleBasisPoints)))
	hasher.U64(uint64(uint32(skill.cooldownMilliseconds)))
	hasher.U64(skill.readyAtTick)
}
