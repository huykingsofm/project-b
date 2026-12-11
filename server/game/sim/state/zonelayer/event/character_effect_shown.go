package event

import "github.com/huykingsofm/project-b/server/game/sim/state"

// CharacterEffectShown says that a character shows an effect at its feet (a level up, a
// breakthrough): the kind, which each client draws and plays in its own way. Whoever sees the body
// is told, and the characters that see by the same owner as the character; a body that is off the
// ground is seen by nobody, so only its character is told.
type CharacterEffectShown struct {
	CharacterID state.CharacterID
	EntityID    state.EntityID
	Kind        state.CharacterEffectKind
	Owners      []state.SightOwner
}

func (CharacterEffectShown) ID() ID { return CharacterEffectShownID }

// Audience is the owners of the sight that sees the body, or the character when none does.
func (event CharacterEffectShown) Audience() state.Audience {
	if len(event.Owners) == 0 {
		return state.AudienceCharacters(event.CharacterID)
	}
	return state.AudienceSightOwners(event.Owners...)
}
