package zonelayer

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DecodeState reads what State.Encode wrote, of the data version given, with the decoders for the
// activities of its characters and for the details of the things of the skills.
func DecodeState(
	reader *binary.Reader, version codec.Version,
	activityDecoder state.ActivityDecoder, skillEntityDetailDecoder state.SkillEntityDetailDecoder,
) (*State, error) {
	zoneID, worldID := reader.Uint[sim.StateID](), reader.Uint[sim.StateID]()
	zoneLayerState := NewState(zoneID, worldID)
	zoneLayerState.tick = reader.Uvarint()
	zoneLayerState.tickMs = uint32(reader.Uvarint())
	zoneLayerState.clock = state.DecodeClock(reader, version)
	length, err := count(reader)
	if err != nil {
		return nil, err
	}
	for range length {
		heldEntity, err := entity.Decode(reader, version, heldKinds, skillEntityDetailDecoder)
		if err != nil {
			return nil, err
		}
		zoneLayerState.entities.Set(heldEntity.ID(), heldEntity)
		zoneLayerState.addToGrid(heldEntity)
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		id := reader.Uint[state.CharacterID]()
		character, err := DecodeCharacter(reader, version)
		if err != nil {
			return nil, err
		}
		zoneLayerState.characters.Set(id, character)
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
		zoneLayerState.chat.Add(row)
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		characterID := reader.Uint[state.CharacterID]()
		entityID := state.EntityID(reader.Uvarint())
		zoneLayerState.bodies.Link(characterID, entityID)
	}
	for _, characterID := range zoneLayerState.characters.Keys() {
		zoneLayerState.fileViewer(characterID)
		if character, _ := zoneLayerState.characters.Get(characterID); character.bodyHidden {
			if bodyID, linked := zoneLayerState.bodies.GetByV1(characterID); linked {
				zoneLayerState.grid.Remove(bodyID)
			}
		}
	}
	zoneLayerState.lastEntityID = reader.Uvarint()
	cellCols, cellRows := reader.Int[int32](), reader.Int[int32]()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if cellCols > 0 && cellRows > 0 {
		zoneLayerState.PrepareOccupancy(cellCols, cellRows)
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		spawner, err := decodeSpawner(reader, version)
		if err != nil {
			return nil, err
		}
		zoneLayerState.spawners.Set(spawner.ID(), spawner)
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		characterID := reader.Uint[state.CharacterID]()
		activities, err := decodeCharacterActivities(reader, version, activityDecoder)
		if err != nil {
			return nil, err
		}
		zoneLayerState.activities.Set(characterID, activities)
	}
	return zoneLayerState, reader.Err()
}

// count reads how many items follow, and refuses a number that claims more than the bytes left can
// hold: an item takes at least one byte.
// heldKinds are the kinds of entity that a zonelayer holds: the ones that its decode accepts.
var heldKinds = []state.KindID{
	state.CharacterKindID, state.ItemKindID, state.StaticKindID, state.RabbitCorpseKindID,
	state.DeerCorpseKindID, state.SkillEntityKindID,
}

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
