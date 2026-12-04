package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// how long an item lies on the ground, in milliseconds, before it is removed
var zoneLayerItemExpiryMilliseconds = config.NewVar[int](
	"zonelayer.item.expiry_milliseconds", config.Range(1, 3_600_000),
)

// lootChanceWholeBasisPoints is a chance of all: a chance of the loot is out of it.
const lootChanceWholeBasisPoints = 10_000

// ZoneLayerCharacterLootDropAction is what a monster of a species drops where it died. For each
// item that the configuration of the species names (`<species>.loot`), it throws the random number
// of the engine, so a replay drops the same, and puts `<species>.loot.<item>.count` items on the
// ground (ZoneLayerItemEntityAddAction) with the chance `<species>.loot.<item>.chance_basis_points`
// out of 10,000. A monster drops several items, one, or none. The items lie on the ground for
// `zonelayer.item.expiry_milliseconds`.
type ZoneLayerCharacterLootDropAction struct {
	Species state.Species
	At      state.Vec
}

// decodeZoneLayerCharacterLootDropAction reads what Encode wrote.
func decodeZoneLayerCharacterLootDropAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterLootDropAction, error) {
	action := ZoneLayerCharacterLootDropAction{
		Species: state.Species(reader.Uint[uint8]()),
		At:      state.DecodeVec(reader, version),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterLootDropAction) ID() sim.ActionID {
	return ZoneLayerCharacterLootDropActionID
}

func (action ZoneLayerCharacterLootDropAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerCharacterLootDropAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterLootDropAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply throws for each item of the loot and puts what it won on the ground.
func (action ZoneLayerCharacterLootDropAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	definition, defined := characterDefinitionsBySpecies[action.Species]
	if !defined || definition.lootItemNames == nil {
		return
	}
	configuration := registry.Config()
	tickLength := max(zoneLayerState.TickLengthMs(), 1)
	expiryTicks := (int64(zoneLayerItemExpiryMilliseconds.Get(configuration)) + tickLength - 1) /
		tickLength
	for _, name := range definition.lootItemNames.Get(configuration) {
		itemID, known := ItemIDByName(name)
		if !known {
			logging.Warn("action: the loot names an item that is none, it is left out",
				"species", definition.configPrefix, "item", name)
			continue
		}
		prefix := definition.configPrefix + ".loot." + name + "."
		chance := config.Lazy(configuration, prefix+"chance_basis_points", parseItemNumber, 0)
		count := config.Lazy(configuration, prefix+"count", parseItemNumber, 1)
		if uint32(context.Rand.IntN(lootChanceWholeBasisPoints)) >= chance || count == 0 {
			continue
		}
		plan.Append(ZoneLayerItemEntityAddAction{
			ItemID: itemID, Count: count, At: action.At, Expiry: uint64(expiryTicks),
		})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterLootDropAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.Species))
	action.At.Encode(writer)
}
