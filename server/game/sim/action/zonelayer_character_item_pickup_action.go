package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// the reach of a pickup: two tiles
var zoneLayerCharacterItemPickupActionRadius = config.NewVar[int](
	"zonelayer.pickup.radius", config.Range(0, 32000),
)

// ZoneLayerCharacterItemPickupAction is a character picking up an item that lies on the ground of
// its zonelayer. The character chooses the exact entity of the item (the client works out which one
// it means), and must be within the pickup radius, in units, of the item: no part of its body
// farther than that from the item.
//
// The item is taken off the ground first, and only then is a message sent to the world to put it in
// the inventory of the character (R12), so the item is never in both places. What does not fit in
// the inventory comes back to the ground (WorldCharacterItemAddAction), and so does the whole stack
// when the message cannot be delivered, in both cases with the same kind, count, position and
// expiry, as a new entity whose expiry starts again.
type ZoneLayerCharacterItemPickupAction struct {
	CharacterID  state.CharacterID
	ItemEntityID state.EntityID
}

// decodeZoneLayerCharacterItemPickupAction reads what Encode wrote.
func decodeZoneLayerCharacterItemPickupAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterItemPickupAction, error) {
	characterID := reader.Uint[state.CharacterID]()
	itemEntityID, err := state.DecodeEntityID(reader)
	if err != nil {
		return ZoneLayerCharacterItemPickupAction{}, err
	}
	return ZoneLayerCharacterItemPickupAction{
		CharacterID: characterID, ItemEntityID: itemEntityID,
	}, reader.Err()
}

func (action ZoneLayerCharacterItemPickupAction) ID() sim.ActionID {
	return ZoneLayerCharacterItemPickupActionID
}

func (action ZoneLayerCharacterItemPickupAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterItemPickupAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterItemPickupAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply takes the item off the ground and sends it to the world.
func (action ZoneLayerCharacterItemPickupAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	character, ok := zoneLayerState.CharacterByID(action.CharacterID)
	if !ok || character.Health() <= 0 {
		return
	}
	body, ok := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !ok {
		return
	}
	item, ok := zoneLayerState.ItemEntityByID(action.ItemEntityID)
	if !ok {
		return
	}
	reach := item.BoundingBox().Grown(
		int32(zoneLayerCharacterItemPickupActionRadius.Get(registry.Config())),
	)
	if !reach.Intersects(body.BoundingBox()) {
		return
	}
	zoneLayerState.RemoveItemEntity(item.ID())
	// If the message cannot be delivered the item goes back to the ground as it was, by the same
	// action that puts an item on the ground anywhere.
	selfID := context.Self
	undo := sim.NewActionMessage(
		selfID,
		onfail.Drop{},
		ZoneLayerItemEntityAddAction{
			ItemID: item.ItemID(), Count: item.Count(), At: item.Position(), Expiry: item.Expiry(),
		},
	)
	registry.Send(
		zoneLayerState.WorldID(), onfail.Compensate{With: undo},
		WorldCharacterItemAddAction{
			CharacterID: action.CharacterID, ItemID: item.ItemID(), Count: item.Count(),
			FromZoneLayerID: selfID, At: item.Position(), Expiry: item.Expiry(),
		},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemPickupAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	action.ItemEntityID.Encode(writer)
}
