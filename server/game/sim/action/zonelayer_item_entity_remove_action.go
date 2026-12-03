package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerItemEntityRemoveAction takes an item off the ground when its time is up. It is set by
// ZoneLayerItemEntityAddAction. An item that was picked up in the meantime is no longer in the
// state, and an entity ID is never used twice in a zonelayer, so then it does nothing.
type ZoneLayerItemEntityRemoveAction struct {
	EntityID state.EntityID
}

// decodeZoneLayerItemEntityRemoveAction reads what Encode wrote.
func decodeZoneLayerItemEntityRemoveAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerItemEntityRemoveAction, error) {
	entityID, err := state.DecodeEntityID(reader)
	if err != nil {
		return ZoneLayerItemEntityRemoveAction{}, err
	}
	return ZoneLayerItemEntityRemoveAction{EntityID: entityID}, nil
}

func (action ZoneLayerItemEntityRemoveAction) ID() sim.ActionID {
	return ZoneLayerItemEntityRemoveActionID
}

func (action ZoneLayerItemEntityRemoveAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerItemEntityRemoveAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerItemEntityRemoveAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply removes the item if it is still on the ground.
func (action ZoneLayerItemEntityRemoveAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.RemoveItemEntity(action.EntityID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerItemEntityRemoveAction) Encode(writer *binary.Writer) {
	action.EntityID.Encode(writer)
}
