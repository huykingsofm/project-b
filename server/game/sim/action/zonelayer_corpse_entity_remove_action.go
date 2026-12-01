package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCorpseEntityRemoveAction takes a corpse off the ground when its time is up: the action
// that lays it sets this one for the tick that the corpse expires at.
type ZoneLayerCorpseEntityRemoveAction struct {
	EntityID state.EntityID
}

// decodeZoneLayerCorpseEntityRemoveAction reads what Encode wrote.
func decodeZoneLayerCorpseEntityRemoveAction(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCorpseEntityRemoveAction, error) {
	id, err := state.DecodeEntityID(r)
	return ZoneLayerCorpseEntityRemoveAction{EntityID: id}, err
}

func (a ZoneLayerCorpseEntityRemoveAction) ID() sim.ActionID {
	return ZoneLayerCorpseEntityRemoveActionID
}

func (a ZoneLayerCorpseEntityRemoveAction) Priority() int16 { return PriorityResolve }

func (a ZoneLayerCorpseEntityRemoveAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerCorpseEntityRemoveAction) Clone() sim.Action[*zonelayerstate.State] { return a }

// Apply removes the corpse.
func (a ZoneLayerCorpseEntityRemoveAction) Apply(
	_ *sim.Context, s *zonelayerstate.State, _ *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	s.RemoveCorpseEntity(a.EntityID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCorpseEntityRemoveAction) Encode(w *binary.Writer) { a.EntityID.Encode(w) }
