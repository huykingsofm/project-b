package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/text"
)

const normalAttackSkillName = "normal_attack"

// The numbers of the normal attack: the least that it reaches, which the weapon that the caster
// wears adds to (normalAttackRangeUnits), the scale of the attack of the caster that it deals, and
// how long it waits after a hit.
var (
	normalAttackMinRangeUnits          = skillNumber(normalAttackSkillName, "min_range_units")
	normalAttackDamageScaleBasisPoints = skillNumber(
		normalAttackSkillName, "damage_scale_basis_points",
	)
	normalAttackCooldownMilliseconds = skillNumber(normalAttackSkillName, "cooldown_milliseconds")
)

// normalAttackSkillDefinition is hitting one character within reach
// (ZoneLayerCharacterNormalAttackTriggerAction).
var normalAttackSkillDefinition = skillDefinition{
	name: normalAttackSkillName,
	numbers: []config.Var[int32]{
		normalAttackMinRangeUnits, normalAttackDamageScaleBasisPoints,
		normalAttackCooldownMilliseconds,
	},
	zoneLayerAction: func(castContext CastContext) sim.Action[*zonelayerstate.State] {
		return ZoneLayerCharacterNormalAttackTriggerAction{
			CharacterID: castContext.CasterID, TargetID: castContext.TargetCharacterID,
			Seq: castContext.Seq,
		}
	},
	rangeUnits: normalAttackRangeUnits,
	cooldownMilliseconds: func(
		configuration config.ReadOnlySnapshot, _ zonelayerstate.Character,
	) int32 {
		return normalAttackCooldownMilliseconds.Get(configuration)
	},
	properties: func(configuration config.ReadOnlySnapshot) []text.Property {
		return []text.Property{
			shownProperty("range", text.Quantity(
				int64(normalAttackMinRangeUnits.Get(configuration)), unitsUnit,
			)),
			hiddenProperty("scale", text.Quantity(
				int64(normalAttackDamageScaleBasisPoints.Get(configuration)), basisPointsUnit,
			)),
			shownProperty("cooldown", text.Quantity(
				int64(normalAttackCooldownMilliseconds.Get(configuration)), millisecondsUnit,
			)),
			hiddenProperty("damage",
				text.Thing(damageContentKind, damageKindNames[PhysicalDamage])),
		}
	},
}

// normalAttackRangeUnits is how far the normal attack of the caster reaches, from the middle of the
// caster to the nearest unit of the body of the target: the least range, and the range of the
// weapon that it wears added (normalAttackRangeUnitsOf).
func normalAttackRangeUnits(
	configuration config.ReadOnlySnapshot, caster zonelayerstate.Character,
) int32 {
	return normalAttackRangeUnitsOf(
		normalAttackMinRangeUnits.Get(configuration), weaponAttackRangeUnits(configuration, caster),
	)
}

// normalAttackRangeUnitsOf is the formula of the reach of the normal attack: the least range, and
// the range of the weapon added (0 for none).
func normalAttackRangeUnitsOf(minRangeUnits, weaponRangeUnits int32) int32 {
	return minRangeUnits + weaponRangeUnits
}
