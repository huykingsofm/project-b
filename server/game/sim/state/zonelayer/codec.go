package zonelayer

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DecodeState reads what State.Encode wrote, of the data version given, with the decoder for the
// skills of its characters and spawners.
func DecodeState(
	r *binary.Reader, version codec.Version, skillDecoder state.SkillDecoder,
) (*State, error) {
	zoneID, worldID := r.Uint[sim.StateID](), r.Uint[sim.StateID]()
	s := NewState(zoneID, worldID)
	s.tick = r.Uvarint()
	s.tickMs = uint32(r.Uvarint())
	n, err := count(r)
	if err != nil {
		return nil, err
	}
	for range n {
		e, err := entity.Decode(r, version, heldKinds)
		if err != nil {
			return nil, err
		}
		s.entities.Set(e.ID(), e)
		s.addToGrid(e)
	}
	if n, err = count(r); err != nil {
		return nil, err
	}
	for range n {
		id := r.Uint[state.CharacterID]()
		c, err := DecodeCharacter(r, version, skillDecoder)
		if err != nil {
			return nil, err
		}
		s.characters.Set(id, c)
	}
	if n, err = count(r); err != nil {
		return nil, err
	}
	rows := make([]ChatMessage, 0, n)
	for range n {
		rows = append(rows, ChatMessage{
			fromID: r.Uint[state.CharacterID](), text: r.String(), tick: r.Uvarint(),
		})
	}
	for _, row := range rows {
		s.chat.Add(row)
	}
	if n, err = count(r); err != nil {
		return nil, err
	}
	for range n {
		characterID := r.Uint[state.CharacterID]()
		entityID := state.EntityID(r.Uvarint())
		s.bodies.Link(characterID, entityID)
	}
	for _, characterID := range s.characters.Keys() {
		s.fileViewer(characterID)
	}
	s.lastEntityID = r.Uvarint()
	cellCols, cellRows := r.Int[int32](), r.Int[int32]()
	if err := r.Err(); err != nil {
		return nil, err
	}
	if cellCols > 0 && cellRows > 0 {
		s.PrepareOccupancy(cellCols, cellRows)
	}
	s.lastSpawnerID = r.Uint[state.SpawnerID]()
	if n, err = count(r); err != nil {
		return nil, err
	}
	for range n {
		spawner, err := decodeSpawner(r, version, skillDecoder)
		if err != nil {
			return nil, err
		}
		s.spawners.Set(spawner.id, spawner)
	}
	return s, r.Err()
}

// count reads how many items follow, and refuses a number that claims more than the bytes left can
// hold: an item takes at least one byte.
// heldKinds are the kinds of entity that a zonelayer holds: the ones that its decode accepts.
var heldKinds = []state.KindID{
	state.CharacterKindID, state.ItemKindID, state.StaticKindID, state.RabbitCorpseKindID,
}

func count(r *binary.Reader) (uint64, error) {
	n := r.Uvarint()
	if err := r.Err(); err != nil {
		return 0, err
	}
	if n > uint64(r.Left()) {
		return 0, fmt.Errorf("%w: %d items", binary.ErrShort, n)
	}
	return n, nil
}
