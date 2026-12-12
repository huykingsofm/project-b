package zone

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/ring"
)

// DecodeState reads what State.Encode wrote, of the data version given.
func DecodeState(
	reader *binary.Reader, version codec.Version,
) (*State, error) {
	zoneState := &State{
		worldID: reader.Uint[sim.StateID](), tick: reader.Uvarint(),
		chat: ring.New[ChatMessage](chatKeep),
	}
	zoneState.tickMs = uint32(reader.Uvarint())
	zoneState.clock = state.DecodeClock(reader, version)
	if err := reader.Err(); err != nil {
		return nil, err
	}
	var err error
	if zoneState.tiles, err = tilemap.Decode(reader, version); err != nil {
		return nil, err
	}
	if zoneState.statics, err = state.DecodeStaticSpecs(reader, version); err != nil {
		return nil, err
	}
	if zoneState.townsfolk, err = state.DecodeTownsfolkSpecs(reader, version); err != nil {
		return nil, err
	}
	length, err := count(reader)
	if err != nil {
		return nil, err
	}
	for range length {
		// a zone holds no thing of a skill, so it has no decoder of their details
		heldEntity, err := entity.Decode(reader, version, heldKinds, nil)
		if err != nil {
			return nil, err
		}
		zoneState.entities.Set(heldEntity.ID(), heldEntity)
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		id := reader.Uint[sim.StateID]()
		zoneState.zoneLayers.Set(id, ZoneLayerSlot{id: id, capacity: reader.Int[int32]()})
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	rows := make([]ChatMessage, 0, length)
	for range length {
		rows = append(rows, ChatMessage{
			fromID: reader.Uint[state.CharacterID](), text: reader.String(), tick: reader.Uvarint(),
		})
	}
	for _, row := range rows {
		zoneState.chat.Add(row)
	}
	zoneState.lastEntityID = reader.Uvarint()
	if zoneState.spiritualQi, err = DecodeSpiritualQiPool(reader); err != nil {
		return nil, err
	}
	return zoneState, reader.Err()
}

// count reads how many items follow, and refuses a number that claims more than the bytes left can
// hold: an item takes at least one byte.
// heldKinds are the kinds of entity that a zone holds: the ones that its decode accepts, the
// exits of its map and the spawners that the world gave it.
var heldKinds = []state.KindID{state.ExitKindID, state.SpawnerKindID}

func count(reader *binary.Reader) (uint64, error) {
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return 0, err
	}
	if count > uint64(reader.Left()) {
		return 0, fmt.Errorf("%w: %d items", binary.ErrShort, count)
	}
	return count, nil
}
