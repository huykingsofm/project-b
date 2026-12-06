package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// how long an item lies on the ground, in milliseconds, before it is removed
var zoneLayerItemExpiryMilliseconds = config.NewVar[int](
	"zonelayer.item.expiry_milliseconds", config.Range(1, 3_600_000),
)

// how far apart, in units, the items of one death lie
var zoneLayerLootSpreadUnits = config.NewVar[int](
	"zonelayer.loot.spread_units", config.Range(1, 256),
)

// lootChanceWholeBasisPoints is a chance of all: a chance of the loot is out of it.
const lootChanceWholeBasisPoints = 10_000

// lootSpreadRings is how many rings of places around the point of the death the items may take;
// an item that finds none of them free lies on the point itself, under the corpse.
const lootSpreadRings = 3

// lootSpreadOffsets are the places that the items of one death take, in order, in steps of the
// spread: each square ring around the point of the death, from its top left corner round
// clockwise; not the point itself, where the corpse lies over it.
var lootSpreadOffsets = lootSpreadOffsetsOf(lootSpreadRings)

// ZoneLayerCharacterLootDropAction is what a monster of a species drops where it died. For each
// item that the configuration of the species names (`<species>.loot`), it throws the random number
// of the engine, so a replay drops the same, and puts `<species>.loot.<item>.count` items on the
// ground (ZoneLayerItemEntityAddAction) with the chance `<species>.loot.<item>.chance_basis_points`
// out of 10,000. A monster drops several items, one, or none. The items lie on the ground for
// `zonelayer.item.expiry_milliseconds`, each on its own place: the free places of the rings around
// where the monster died, `zonelayer.loot.spread_units` apart, and not where its corpse lies.
type ZoneLayerCharacterLootDropAction struct {
	Species state.Species
	Form    state.FormID
	At      state.Vec
}

// decodeZoneLayerCharacterLootDropAction reads what Encode wrote.
func decodeZoneLayerCharacterLootDropAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterLootDropAction, error) {
	action := ZoneLayerCharacterLootDropAction{
		Species: state.Species(reader.Uint[uint8]()),
		Form:    state.FormID(reader.Uint[uint8]()),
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
	definition, defined := formDefinitionOf(action.Species, action.Form)
	if !defined || definition.lootItemNames == nil {
		return
	}
	configuration := registry.Config()
	tickLength := max(zoneLayerState.TickLengthMs(), 1)
	expiryTicks := (int64(zoneLayerItemExpiryMilliseconds.Get(configuration)) + tickLength - 1) /
		tickLength
	places := lootPlaces{
		at: action.At, step: int32(zoneLayerLootSpreadUnits.Get(configuration)),
		free: func(state.Vec) bool { return true },
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err == nil && zoneLayerState.OccupancyReady() {
		places.free = zone.TileMap().WithOccupancy(zoneLayerState.Occupancy()).Free
	}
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
			ItemID: itemID, Count: count, At: places.next(), From: action.At,
			Expiry: uint64(expiryTicks),
		})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterLootDropAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.Species))
	writer.Uvarint(uint64(action.Form))
	action.At.Encode(writer)
}

// lootPlaces hands out the places of the items of one death, in the order of lootSpreadOffsets,
// skipping the ones that are not free.
type lootPlaces struct {
	at    state.Vec
	step  int32
	free  func(state.Vec) bool
	taken int
}

// next is the next free place, or the point of the death when none is left.
func (places *lootPlaces) next() state.Vec {
	for places.taken < len(lootSpreadOffsets) {
		offset := lootSpreadOffsets[places.taken]
		places.taken++
		at := state.Vec{
			X: places.at.X + offset.X*places.step, Y: places.at.Y + offset.Y*places.step,
		}
		if places.free(at) {
			return at
		}
	}
	return places.at
}

// lootSpreadOffsetsOf is each square ring up to `rings` around the point, from its top left corner
// round clockwise, in steps.
func lootSpreadOffsetsOf(rings int32) []state.Vec {
	var offsets []state.Vec
	for ring := int32(1); ring <= rings; ring++ {
		for x := -ring; x < ring; x++ {
			offsets = append(offsets, state.Vec{X: x, Y: -ring})
		}
		for y := -ring; y < ring; y++ {
			offsets = append(offsets, state.Vec{X: ring, Y: y})
		}
		for x := ring; x > -ring; x-- {
			offsets = append(offsets, state.Vec{X: x, Y: ring})
		}
		for y := ring; y > -ring; y-- {
			offsets = append(offsets, state.Vec{X: -ring, Y: y})
		}
	}
	return offsets
}
