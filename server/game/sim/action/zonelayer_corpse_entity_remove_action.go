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
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCorpseEntityRemoveAction, error) {
	id, err := state.DecodeEntityID(reader)
	return ZoneLayerCorpseEntityRemoveAction{EntityID: id}, err
}

func (action ZoneLayerCorpseEntityRemoveAction) ID() sim.ActionID {
	return ZoneLayerCorpseEntityRemoveActionID
}

func (action ZoneLayerCorpseEntityRemoveAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerCorpseEntityRemoveAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCorpseEntityRemoveAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply removes the corpse.
func (action ZoneLayerCorpseEntityRemoveAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.RemoveCorpseEntity(action.EntityID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCorpseEntityRemoveAction) Encode(writer *binary.Writer) {
	action.EntityID.Encode(writer)
}
