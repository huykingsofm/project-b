package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SeclusionActivity is a character in seclusion: it stands still and absorbs the spiritual qi of
// its zone (absorptionRulesByKind), and anything else that it does ends it. It holds nothing.
type SeclusionActivity struct{}

func decodeSeclusionActivity(reader *binary.Reader, _ codec.Version) (state.Activity, error) {
	return SeclusionActivity{}, reader.Err()
}

func (SeclusionActivity) Kind() state.ActivityKindID { return SeclusionActivityKindID }

// EndTick is 0: a seclusion ends when the player ends it, or when something else does.
func (SeclusionActivity) EndTick() uint64 { return 0 }

// Clone returns the activity itself: it holds nothing.
func (activity SeclusionActivity) Clone() state.Activity { return activity }

// Encode writes nothing: the activity has no field.
func (SeclusionActivity) Encode(*binary.Writer) {}

// Hash adds nothing: the activity has no field.
func (SeclusionActivity) Hash(*sim.Hasher) {}
