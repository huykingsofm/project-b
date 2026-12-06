package world

import "github.com/huykingsofm/project-b/server/game/sim/state"

// WorldView is what a viewer is told of the world when it subscribes: the character that it plays,
// 0 when none, so that a player that missed PlayerCharacterCreated knows it still. The rest of what
// the world keeps is told by its events, and the items of a character are in the view of its
// zonelayer.
type WorldView struct {
	OwnCharacterID state.CharacterID
}
