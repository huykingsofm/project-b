package command

import (
	"errors"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharactersRemoveCommand asks to take characters out of the world for good, the ones of
// them that stand in this zonelayer. It is sent for the characters of guests that no connection
// holds.
type ZoneLayerCharactersRemoveCommand struct {
	CharacterIDs []state.CharacterID
}

// decodeZoneLayerCharactersRemoveCommand reads what Encode wrote.
func decodeZoneLayerCharactersRemoveCommand(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharactersRemoveCommand, error) {
	count := r.Uvarint()
	if r.Err() != nil {
		return ZoneLayerCharactersRemoveCommand{}, r.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(r.Left()) {
		return ZoneLayerCharactersRemoveCommand{}, errors.New("command: more characters than bytes")
	}
	var ids []state.CharacterID
	for range count {
		ids = append(ids, r.Uint[state.CharacterID]())
	}
	return ZoneLayerCharactersRemoveCommand{CharacterIDs: ids}, r.Err()
}

func (ZoneLayerCharactersRemoveCommand) ID() sim.CommandID {
	return ZoneLayerCharactersRemoveCommandID
}

// Clone returns the command with a copy of the list of IDs.
func (c ZoneLayerCharactersRemoveCommand) Clone() sim.Command[*zonelayerstate.State] {
	c.CharacterIDs = slices.Clone(c.CharacterIDs)
	return c
}

func (c ZoneLayerCharactersRemoveCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharactersRemoveAction{CharacterIDs: c.CharacterIDs},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c ZoneLayerCharactersRemoveCommand) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(len(c.CharacterIDs)))
	for _, id := range c.CharacterIDs {
		w.Uvarint(uint64(id))
	}
	return nil
}
