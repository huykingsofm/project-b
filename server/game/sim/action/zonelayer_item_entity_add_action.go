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
// comes to the ground anywhere: the loot of a monster that died, and what a pickup leaves because
// the inventory is full, which keeps its kind and position, gets a new entity and the time that the
// item had left. From is where the items fell from (where the monster died, for its loot),
// which the clients show them fly from; it is At for items put down where they lie.
type ZoneLayerItemEntityAddAction struct {
	ItemID state.ItemID
	Count  uint32
	At     state.Vec
	From   state.Vec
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
		From:   state.DecodeVec(reader, version),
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
	var expiresAt uint64
	if action.Expiry > 0 {
		expiresAt = context.Tick + action.Expiry
	}
	id := zoneLayerState.AddItemEntity(
		action.ItemID, action.Count, action.At, action.From, expiresAt,
	)
	if expiresAt > 0 {
		registry.ToSelfAt(expiresAt, ZoneLayerItemEntityRemoveAction{EntityID: id})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerItemEntityAddAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.ItemID))
	writer.Uvarint(uint64(action.Count))
	action.At.Encode(writer)
	action.From.Encode(writer)
	writer.Uvarint(action.Expiry)
}
