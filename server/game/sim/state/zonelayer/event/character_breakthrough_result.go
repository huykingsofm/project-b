package event

import "github.com/huykingsofm/project-b/server/game/sim/state"

// CharacterBreakthroughResult says that a character tried a breakthrough, whether it went through,
// and how many milliseconds are left before it can try again. Only the character is told.
type CharacterBreakthroughResult struct {
	CharacterID  state.CharacterID
	Success      bool
	Milliseconds uint64
}

func (CharacterBreakthroughResult) ID() ID { return CharacterBreakthroughResultID }

// Audience is the character.
func (event CharacterBreakthroughResult) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
