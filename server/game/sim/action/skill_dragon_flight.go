package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/text"
)

const dragonFlightSkillName = "dragon_flight"

// The numbers of dragon flight. The caster charges it while the key is held: its range grows evenly
// from RangeUnits to MaxRangeUnits in ChargeMilliseconds, and stays, and the charge is broken
// HoldMilliseconds after it started; a broken charge leaves BrokenCooldownPercent of the cooldown.
// The dragons start StartUnits from the caster, reach RadiusUnits from their middle, and fly
// SpeedPerSecond to the range, hitting with magic damage of the scale.
var (
	dragonFlightRangeUnits            = skillNumber(dragonFlightSkillName, "range_units")
	dragonFlightMaxRangeUnits         = skillNumber(dragonFlightSkillName, "max_range_units")
	dragonFlightChargeMilliseconds    = skillNumber(dragonFlightSkillName, "charge_milliseconds")
	dragonFlightHoldMilliseconds      = skillNumber(dragonFlightSkillName, "hold_milliseconds")
	dragonFlightBrokenCooldownPercent = skillNumber(
		dragonFlightSkillName, "broken_cooldown_percent",
	)
	dragonFlightStartUnits             = skillNumber(dragonFlightSkillName, "start_units")
	dragonFlightRadiusUnits            = skillNumber(dragonFlightSkillName, "radius_units")
	dragonFlightBodyUnits              = skillNumber(dragonFlightSkillName, "body_units")
	dragonFlightChargeMoveSpeedPercent = skillNumber(
		dragonFlightSkillName, "charge_move_speed_percent",
	)
	dragonFlightSpeedPerSecond         = skillNumber(dragonFlightSkillName, "speed_per_second")
	dragonFlightDamageScaleBasisPoints = skillNumber(
		dragonFlightSkillName, "damage_scale_basis_points",
	)
	dragonFlightCooldownMilliseconds = skillNumber(dragonFlightSkillName, "cooldown_milliseconds")
)

// dragonFlightSkillDefinition is dragons cast toward a point after a charge, which go through
// what they hit: a press starts the charge (DragonFlightChargeActivity) and a second cast, the
// release of the key or a click, sends the dragons with the range that the charge reached
// (ZoneLayerCharacterDragonFlightTriggerAction); the dragons are a SkillEntity
// (DragonFlightEntityDetail) that ZoneLayerSkillEntityDragonFlightMoveAction flies.
var dragonFlightSkillDefinition = skillDefinition{
	name: dragonFlightSkillName,
	numbers: []config.Var[int32]{
		dragonFlightRangeUnits, dragonFlightMaxRangeUnits, dragonFlightChargeMilliseconds,
		dragonFlightHoldMilliseconds, dragonFlightBrokenCooldownPercent, dragonFlightStartUnits,
		dragonFlightRadiusUnits, dragonFlightBodyUnits, dragonFlightSpeedPerSecond,
		dragonFlightDamageScaleBasisPoints, dragonFlightCooldownMilliseconds,
		dragonFlightChargeMoveSpeedPercent,
	},
	zoneLayerAction: func(castContext CastContext) sim.Action[*zonelayerstate.State] {
		return ZoneLayerCharacterDragonFlightTriggerAction{
			CharacterID: castContext.CasterID, TargetPoint: castContext.TargetPoint,
			Seq: castContext.Seq,
		}
	},
	rangeUnits: func(configuration config.ReadOnlySnapshot, _ zonelayerstate.Character) int32 {
		return dragonFlightRangeUnits.Get(configuration)
	},
	cooldownMilliseconds: func(
		configuration config.ReadOnlySnapshot, _ zonelayerstate.Character,
	) int32 {
		return dragonFlightCooldownMilliseconds.Get(configuration)
	},
	properties: func(configuration config.ReadOnlySnapshot) []text.Property {
		return []text.Property{
			shownProperty("range", text.Quantity(
				int64(dragonFlightRangeUnits.Get(configuration)), unitsUnit,
			)),
			shownProperty("max_range", text.Quantity(
				int64(dragonFlightMaxRangeUnits.Get(configuration)), unitsUnit,
			)),
			hiddenProperty("charge", text.Quantity(
				int64(dragonFlightChargeMilliseconds.Get(configuration)), millisecondsUnit,
			)),
			hiddenProperty("hold", text.Quantity(
				int64(dragonFlightHoldMilliseconds.Get(configuration)), millisecondsUnit,
			)),
			hiddenProperty("scale", text.Quantity(
				int64(dragonFlightDamageScaleBasisPoints.Get(configuration)), basisPointsUnit,
			)),
			shownProperty("cooldown", text.Quantity(
				int64(dragonFlightCooldownMilliseconds.Get(configuration)), millisecondsUnit,
			)),
			hiddenProperty("broken_cooldown", text.Quantity(int64(partOfCooldown(
				dragonFlightCooldownMilliseconds.Get(configuration),
				dragonFlightBrokenCooldownPercent.Get(configuration),
			)), millisecondsUnit)),
			hiddenProperty("damage", text.Thing(damageContentKind, damageKindNames[MagicDamage])),
			hiddenProperty("speed", text.Quantity(
				int64(dragonFlightSpeedPerSecond.Get(configuration)), unitsPerSecond,
			)),
		}
	},
}

// dragonFlightChargedRangeUnits is how far the dragons fly after a charge of chargedMilliseconds
// (grownEvenly, the formula `dragon_flight.range_units`).
func dragonFlightChargedRangeUnits(
	configuration config.ReadOnlySnapshot, chargedMilliseconds int64,
) int32 {
	return grownEvenly(
		dragonFlightRangeUnits.Get(configuration), dragonFlightMaxRangeUnits.Get(configuration),
		int64(dragonFlightChargeMilliseconds.Get(configuration)), chargedMilliseconds,
	)
}
