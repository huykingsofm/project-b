package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

var (
	worldCharacterItemAddActionInventorySlotLimit = config.NewVar[int](
		"world.inventory.slots", config.Range(1, 1000),
	)
	worldCharacterItemAddActionStackLimit = config.NewVar[int](
		"world.inventory.stack_limit", config.Range(1, 100000),
	)
)

// WorldCharacterItemAddAction puts items in the inventory of a character. It is a message from a
// zonelayer: the items of a character belong to the world, and the zonelayer that gives them up has
// already taken them off its ground (R12).
//
// What does not fit in the inventory goes back to the zonelayer it came from, to the same place
// (ZoneLayerItemEntityAddAction), so nothing is lost by a full inventory.
type WorldCharacterItemAddAction struct {
	CharacterID state.CharacterID
	ItemID      state.ItemID
	Count       uint32

	// Where the items came from, so what does not fit can be put back.
	FromZoneLayerID sim.StateID
	At              state.Vec
	Expiry          uint64
}

// decodeWorldCharacterItemAddAction reads what Encode wrote.
func decodeWorldCharacterItemAddAction(
	reader *binary.Reader, version codec.Version,
) (WorldCharacterItemAddAction, error) {
	action := WorldCharacterItemAddAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		ItemID:          reader.Uint[state.ItemID](),
		Count:           reader.Uint[uint32](),
		FromZoneLayerID: reader.Uint[sim.StateID](),
		At:              state.DecodeVec(reader, version),
		Expiry:          reader.Uvarint(),
	}
	return action, reader.Err()
}

func (action WorldCharacterItemAddAction) ID() sim.ActionID { return WorldCharacterItemAddActionID }

func (action WorldCharacterItemAddAction) Priority() int16 { return PriorityResolve }

func (action WorldCharacterItemAddAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action WorldCharacterItemAddAction) Clone() sim.Action[*worldstate.State] {
	return action
}

// Apply adds the items and sends back the ones that did not fit.
func (action WorldCharacterItemAddAction) Apply(
	context *sim.Context, worldState *worldstate.State,
	registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	left := worldState.AddItemToCharacter(action.CharacterID, action.ItemID, action.Count,
		worldCharacterItemAddActionInventorySlotLimit.Get(registry.Config()), uint32(
			worldCharacterItemAddActionStackLimit.Get(registry.Config()),
		))
	if left == 0 {
		return
	}
	registry.Send(
		action.FromZoneLayerID,
		onfail.Drop{},
		ZoneLayerItemEntityAddAction{
			ItemID: action.ItemID, Count: left, At: action.At, Expiry: action.Expiry,
		},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldCharacterItemAddAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.ItemID))
	writer.Uvarint(uint64(action.Count))
	writer.Uvarint(uint64(action.FromZoneLayerID))
	action.At.Encode(writer)
	writer.Uvarint(action.Expiry)
}
