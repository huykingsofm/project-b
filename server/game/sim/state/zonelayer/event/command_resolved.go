package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CommandResolved says that a command of a character, which carried the number Seq that its client
// gave it, took effect in this tick, and which entities it made. The tick is the one of the batch
// that holds the event.
type CommandResolved struct {
	CharacterID state.CharacterID
	Seq         uint32
	EntityIDs   state.EntityIDs
}

func (CommandResolved) ID() ID { return CommandResolvedID }

// Audience is the character whose command it was, and nobody else.
func (event CommandResolved) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
