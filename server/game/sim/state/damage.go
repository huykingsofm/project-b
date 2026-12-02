package state

// BasisPointsPerWhole is how many basis points make a whole: a scale of 10,000 is 100 percent, so
// a scale has two decimals of a percent and is a whole number.
const BasisPointsPerWhole int32 = 10_000

// maxDamage is the most damage that one skill deals, so that a damage always fits a health.
const maxDamage int32 = 1<<31 - 1

// DamageOf is how much damage a skill deals: the attack of the caster times the scale of the
// skill, less the defense of the target, and never less than 0. The product is worked out whole
// and divided by BasisPointsPerWhole, which drops what is left.
func DamageOf(attack, damageScaleBasisPoints, defense int32) int32 {
	scaled := int64(attack) * int64(damageScaleBasisPoints) / int64(BasisPointsPerWhole)
	return int32(max(0, min(scaled-int64(defense), int64(maxDamage))))
}
