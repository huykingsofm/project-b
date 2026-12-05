package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// DamageKind is what a hit is made of, which says the stat of the caster that it scales and the
// stat of the target that is taken away from it. A kind is never renumbered, because checkpoints
// and the event log write it.
type DamageKind uint8

// The kinds of damage; 0 is none, and a hit of no kind does nothing.
const (
	// PhysicalDamage scales the physical attack and is lessened by the physical defense.
	PhysicalDamage DamageKind = iota + 1
	// MagicDamage scales the magic attack and is lessened by the magic defense.
	MagicDamage
)

// damageKindNames are the names of the kinds of damage, which their words are keyed by (R0).
var damageKindNames = map[DamageKind]string{PhysicalDamage: "physical", MagicDamage: "magic"}

// damageStatsByKind is, for each kind of damage, the attack of the caster and the defense of the
// target that it reads (R0): a new kind is a new entry.
var damageStatsByKind = map[DamageKind]func(caster, target state.CharacterStats) (int32, int32){
	PhysicalDamage: func(caster, target state.CharacterStats) (int32, int32) {
		return caster.PhysicalAttack, target.PhysicalDefense
	},
	MagicDamage: func(caster, target state.CharacterStats) (int32, int32) {
		return caster.MagicAttack, target.MagicDefense
	},
}
