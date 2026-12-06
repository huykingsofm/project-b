package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WalkActivity is a character going through the points of a move
// (ZoneLayerCharacterMoveToAction, which holds the points). It holds nothing.
type WalkActivity struct{}

func decodeWalkActivity(reader *binary.Reader, _ codec.Version) (state.Activity, error) {
	return WalkActivity{}, reader.Err()
}

func (WalkActivity) Kind() state.ActivityKindID { return WalkActivityKindID }

// EndTick is 0: a walk ends where its points end, which the move holds.
func (WalkActivity) EndTick() uint64 { return 0 }

// Clone returns the activity itself: it holds nothing.
func (activity WalkActivity) Clone() state.Activity { return activity }

// Encode writes nothing: the activity has no field.
func (WalkActivity) Encode(*binary.Writer) {}

// Hash adds nothing: the activity has no field.
func (WalkActivity) Hash(*sim.Hasher) {}
