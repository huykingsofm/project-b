package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// the reach of a pickup, in units (in the world file as far as the normal attack reaches); told to
// the client, which walks until it is in reach
var zoneLayerCharacterItemPickupActionRadius = config.NewVar[int](
	"zonelayer.pickup.radius", config.Range(0, 32000), config.Public,
)

// ZoneLayerCharacterItemPickupAction is a character picking up an item that lies on the ground of
// its zonelayer. The character chooses the exact entity of the item (the client works out which one
// it means), and its body must reach within the pickup radius, in units, of the item: the square of
// the body meets the square of the item grown by the radius.
//
// The items go in the inventory of the character in the same action: the inventory is in the
// character, which the zonelayer holds (R12). The item is always taken off, for the clients to show
// it fly into the character. What does not fit, all of it or the rest of a stack, is put back
// (ZoneLayerItemEntityAddAction) with the same kind and position, as a new entity that falls from
// the character and lies for the time that the item had left, and the character is told that its
// inventory is full.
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

// Apply puts the item in the inventory, and what does not fit back on the ground.
func (action ZoneLayerCharacterItemPickupAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	character, ok := zoneLayerState.CharacterByID(action.CharacterID)
	if !ok || character.Health() <= 0 {
		return
	}
	breakCharacterActivitiesByOtherAction(
		context, registry.Config(), zoneLayerState, action.CharacterID,
	)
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
	stackLimit, known := itemStackLimitOf(item.ItemID(), registry.Config())
	if !known {
		return
	}
	fitting := min(item.Count(), character.Inventory().RoomFor(item.ItemID(), stackLimit))
	zoneLayerState.RemoveItemEntityInto(item.ID(), body.ID())
	if fitting > 0 {
		zoneLayerState.AddItemToCharacter(action.CharacterID, item.ItemID(), fitting, stackLimit)
	}
	if left := item.Count() - fitting; left > 0 {
		plan.Append(ZoneLayerItemEntityAddAction{
			ItemID: item.ItemID(), Count: left, At: item.Position(), From: body.Position(),
			Expiry: timeLeftOf(item, context.Tick),
		})
		zoneLayerState.TellInventoryFull(action.CharacterID)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemPickupAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	action.ItemEntityID.Encode(writer)
}

// timeLeftOf is how many ticks an item has left to lie on the ground at the tick, at least 1; 0 for
// an item that lies for ever.
func timeLeftOf(item entity.ItemEntity, tick uint64) uint64 {
	if item.Expiry() == 0 {
		return 0
	}
	return max(item.Expiry(), tick+1) - tick
}
