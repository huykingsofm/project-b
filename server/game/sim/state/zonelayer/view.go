package zonelayer

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ZoneLayerView is what a viewer is told of a zonelayer: the entities in it, and which of them is
// its own body when it holds a character that is there. It is a value that shares nothing with the
// state it was made from.
type ZoneLayerView struct {
	ZoneID            sim.StateID
	ViewerCharacterID state.CharacterID // 0 when the viewer holds no character in the zonelayer
	ViewerEntityID    state.EntityID
	// ViewerSight is how far the character of the viewer sees, in units; 0 when the viewer holds
	// no character in the zonelayer.
	ViewerSight int32
	Entities    []state.EntityView
}
