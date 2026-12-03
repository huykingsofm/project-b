package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerItemEntityAddAction puts a stack of items on the ground of the zonelayer and sets the
// removal of it (ZoneLayerItemEntityRemoveAction) for the end of its expiry. It is how an item
// comes to the ground anywhere, and how it comes back when it could not be taken: the world sends
// it when the inventory is full, and a pickup sends it to its own zonelayer when its message to the
// world cannot be delivered. The item keeps its kind, count, position and expiry, gets a new
// entity, and its expiry starts again.
type ZoneLayerItemEntityAddAction struct {
	ItemID state.ItemID
	Count  uint32
	At     state.Vec
	// Expiry is how long the item lies on the ground; 0 means for ever.
	Expiry uint64
}

// decodeZoneLayerItemEntityAddAction reads what Encode wrote.
func decodeZoneLayerItemEntityAddAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerItemEntityAddAction, error) {
	action := ZoneLayerItemEntityAddAction{
		ItemID: reader.Uint[state.ItemID](),
		Count:  reader.Uint[uint32](),
		At:     state.DecodeVec(reader, version),
		Expiry: reader.Uvarint(),
	}
	return action, reader.Err()
}

func (
	action ZoneLayerItemEntityAddAction,
) ID() sim.ActionID {
	return ZoneLayerItemEntityAddActionID
}

func (action ZoneLayerItemEntityAddAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerItemEntityAddAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerItemEntityAddAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply puts the items on the ground and sets their removal.
func (action ZoneLayerItemEntityAddAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if action.Count == 0 {
		return
	}
	id := zoneLayerState.AddItemEntity(action.ItemID, action.Count, action.At, action.Expiry)
	if action.Expiry > 0 {
		registry.ToSelfAt(context.Tick+action.Expiry, ZoneLayerItemEntityRemoveAction{EntityID: id})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerItemEntityAddAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.ItemID))
	writer.Uvarint(uint64(action.Count))
	action.At.Encode(writer)
	writer.Uvarint(action.Expiry)
}
