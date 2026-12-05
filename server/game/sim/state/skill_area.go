package state

// The shapes of what a skill hits.
const (
	// SkillAreaLine is a band from the caster toward the point that the skill is cast at.
	SkillAreaLine SkillAreaShape = iota + 1
	// SkillAreaAtPoint is a circle at the point that the skill is cast at.
	SkillAreaAtPoint
	// SkillAreaAroundCaster is a circle around the caster.
	SkillAreaAroundCaster
)

// SkillAreaShape is the shape of what a skill hits.
type SkillAreaShape uint8

// SkillArea is what a skill hits, in units: a line from StartUnits to EndUnits away from the
// caster, RadiusUnits wide on each side; or a circle of RadiusUnits at the point, or around the
// caster. A client draws it while the skill is aimed.
type SkillArea struct {
	Shape                             SkillAreaShape
	StartUnits, EndUnits, RadiusUnits int32
}
