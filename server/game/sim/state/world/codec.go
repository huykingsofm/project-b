package world

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/ring"
)

// DecodeState reads what State.Encode wrote, of the data version given.
func DecodeState(reader *binary.Reader, _ codec.Version) (*State, error) {
	worldState := &State{
		tick: reader.Uvarint(), privateChat: ring.New[PrivateChatMessage](chatKeep),
	}
	worldState.tickMs = uint32(reader.Uvarint())
	length, err := count(reader)
	if err != nil {
		return nil, err
	}
	for range length {
		worldState.zones = append(worldState.zones, reader.Uint[sim.StateID]())
	}
	if err = reader.Err(); err != nil {
		return nil, err
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	rows := make([]PrivateChatMessage, 0, length)
	for range length {
		rows = append(rows, PrivateChatMessage{
			fromID: reader.Uint[state.PlayerID](), toID: reader.Uint[state.PlayerID](),
			text: reader.String(), tick: reader.Uvarint(),
		})
	}
	for _, row := range rows {
		worldState.privateChat.Add(row)
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		characterID := reader.Uint[state.CharacterID]()
		slots, err := count(reader)
		if err != nil {
			return nil, err
		}
		inventory := Inventory{slots: make([]InventorySlot, 0, slots)}
		for range slots {
			inventory.slots = append(
				inventory.slots,
				InventorySlot{itemID: reader.Uint[state.ItemID](), count: reader.Uint[uint32]()},
			)
		}
		worldState.inventories.Set(characterID, inventory)
	}
	worldState.lastCharacterID = reader.Uint[state.CharacterID]()
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		playerID, characterID := reader.Uint[state.PlayerID](), reader.Uint[state.CharacterID]()
		_, characterTwice := worldState.characters.GetByV2(characterID)
		_, playerTwice := worldState.characters.GetByV1(playerID)
		if characterTwice || playerTwice || characterID == 0 ||
			characterID > worldState.lastCharacterID {
			return nil, fmt.Errorf(
				"the player %d has the character %d twice or wrongly", playerID, characterID,
			)
		}
		worldState.characters.Link(playerID, characterID)
		worldState.characterNames.Set(characterID, reader.String())
	}
	if length, err = count(reader); err != nil {
		return nil, err
	}
	for range length {
		group, err := state.DecodeGroup(reader)
		if err != nil {
			return nil, err
		}
		worldState.groups.Set(group.ID, group)
	}
	return worldState, reader.Err()
}

// count reads how many items follow, and refuses a number that claims more than the bytes left can
// hold: an item takes at least one byte.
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
