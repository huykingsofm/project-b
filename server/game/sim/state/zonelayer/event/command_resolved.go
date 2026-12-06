package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CommandResolved says that a command of a character, which carried the number Seq that its client
// gave it, was dealt with in this tick: it took effect and made the entities, or an activity of
// the character, of the kind RefusedBy (0 for none), refused it. The tick is the one of the batch
// that holds the event.
type CommandResolved struct {
	CharacterID state.CharacterID
	Seq         uint32
	EntityIDs   state.EntityIDs
	RefusedBy   state.ActivityKindID
}

func (CommandResolved) ID() ID { return CommandResolvedID }

// Audience is the character whose command it was, and nobody else.
func (event CommandResolved) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
