package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// PlayerJoined says a player has a character in the world: the one that joined now, or the one it
// had when it asked to join again. The adapter learns from it which character a player plays.
type PlayerJoined struct {
	PlayerID    state.PlayerID
	CharacterID state.CharacterID
	Name        string
}

func (PlayerJoined) ID() ID { return PlayerJoinedID }

// Audience is the player, and nobody else.
func (event PlayerJoined) Audience() state.Audience {
	return state.AudiencePlayers(event.PlayerID)
}
