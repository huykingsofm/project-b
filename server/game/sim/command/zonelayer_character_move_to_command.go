package command

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterMoveToCommand asks to go through a list of points, the last of which is where
// the move ends. It replaces any order that the character has. The client works out the points;
// the server steps straight toward each.
type ZoneLayerCharacterMoveToCommand struct {
	CharacterID state.CharacterID
	Points      []state.Vec
}

// decodeZoneLayerCharacterMoveToCommand reads what Encode wrote.
func decodeZoneLayerCharacterMoveToCommand(
	r *binary.Reader, version codec.Version,
) (ZoneLayerCharacterMoveToCommand, error) {
	c := ZoneLayerCharacterMoveToCommand{CharacterID: r.Uint[state.CharacterID]()}
	points, err := state.DecodeVecs(r, version)
	c.Points = points
	if err != nil {
		return c, err
	}
	return c, r.Err()
}

func (ZoneLayerCharacterMoveToCommand) ID() sim.CommandID {
	return ZoneLayerCharacterMoveToCommandID
}

// Clone returns a copy that shares its points with nothing: the sender keeps the command it sent.
func (c ZoneLayerCharacterMoveToCommand) Clone() sim.Command[*zonelayerstate.State] {
	c.Points = slices.Clone(c.Points)
	return c
}

func (c ZoneLayerCharacterMoveToCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: c.CharacterID},
		action.ZoneLayerCharacterMoveToAction{
			CharacterID: c.CharacterID, Walk: tilemap.NewWalk(c.Points),
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c ZoneLayerCharacterMoveToCommand) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(c.CharacterID))
	state.EncodeVecs(w, c.Points)
	return nil
}
