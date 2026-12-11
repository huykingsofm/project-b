package state

// CharacterEffectKind is a visual effect with a sound that a character shows at its feet for
// something that happened to it: a number of a register that only grows, and 0 is none. The server
// tells the kind and each client draws and plays what it maps the kind to.
type CharacterEffectKind uint8

const (
	// EffectLevelUp is shown when the level of a character goes up.
	EffectLevelUp CharacterEffectKind = iota + 1
	// EffectBreakthroughSuccess is shown when a breakthrough takes a character up a step.
	EffectBreakthroughSuccess
	// EffectBreakthroughFailure is shown when a breakthrough fails.
	EffectBreakthroughFailure
	characterEffectKindEnd
)

// IsKnown says whether the kind is one of the register.
func (kind CharacterEffectKind) IsKnown() bool {
	return kind >= EffectLevelUp && kind < characterEffectKindEnd
}
