package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// PlayerCharacterCreated says a player has a new character: the answer to its CreateCharacter. The
// adapter learns from it which character a player plays.
type PlayerCharacterCreated struct {
	PlayerID    state.PlayerID
	CharacterID state.CharacterID
	Name        string
}

func (PlayerCharacterCreated) ID() ID { return PlayerCharacterCreatedID }

// Audience is the player, and nobody else.
func (event PlayerCharacterCreated) Audience() state.Audience {
	return state.AudiencePlayers(event.PlayerID)
}
