package event

import "github.com/huykingsofm/project-b/server/game/sim/state"

// CharacterRespawnScheduled says that a character died and comes back at the spawn point after
// the milliseconds. Only the character is told: the others see its body fall.
type CharacterRespawnScheduled struct {
	CharacterID  state.CharacterID
	Milliseconds uint64
}

func (CharacterRespawnScheduled) ID() ID { return CharacterRespawnScheduledID }

// Audience is the character.
func (event CharacterRespawnScheduled) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
