package event

import "github.com/huykingsofm/project-b/server/game/sim/state"

// CharacterSaid says that a character said a line, which shows over its head: the kind of line and
// the number of the variant that its client picked (the text is the clients'). Whoever sees the
// body is told, and the characters that see by the same owner as the speaker. A body that is off
// the ground is seen by nobody, so only its character is told.
type CharacterSaid struct {
	CharacterID state.CharacterID
	EntityID    state.EntityID
	Kind        state.BubbleKind
	Variant     uint32
	Owners      []state.SightOwner
}

func (CharacterSaid) ID() ID { return CharacterSaidID }

// Audience is the owners of the sight that sees the body, or the character when none does.
func (event CharacterSaid) Audience() state.Audience {
	if len(event.Owners) == 0 {
		return state.AudienceCharacters(event.CharacterID)
	}
	return state.AudienceSightOwners(event.Owners...)
}
