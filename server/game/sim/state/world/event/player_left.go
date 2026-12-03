package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// PlayerLeft says a player has no character in the world any more: the world forgot the character
// that it played. Only the adapter is told: a client has no connection to be told on when its
// character is gone for good.
type PlayerLeft struct {
	PlayerID    state.PlayerID
	CharacterID state.CharacterID
}

func (PlayerLeft) ID() ID { return PlayerLeftID }

// Audience is the player, and nobody else.
func (event PlayerLeft) Audience() state.Audience {
	return state.AudiencePlayers(event.PlayerID)
}
