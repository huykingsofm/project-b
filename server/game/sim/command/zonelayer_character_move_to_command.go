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
// the server steps straight toward each. A client that predicts the move gives it a number, Seq,
// and is told in which tick it took effect (0 is no number).
type ZoneLayerCharacterMoveToCommand struct {
	CharacterID state.CharacterID
	Points      []state.Vec
	Seq         uint32
}

// decodeZoneLayerCharacterMoveToCommand reads what Encode wrote.
func decodeZoneLayerCharacterMoveToCommand(
	r *binary.Reader, version codec.Version,
) (ZoneLayerCharacterMoveToCommand, error) {
	c := ZoneLayerCharacterMoveToCommand{
		CharacterID: r.Uint[state.CharacterID](), Seq: r.Uint[uint32](),
	}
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
	actions := make([]sim.Action[*zonelayerstate.State], 0, 3)
	if c.Seq != 0 {
		actions = append(actions, action.ZoneLayerCharacterCommandResolveAction{
			CharacterID: c.CharacterID, Seq: c.Seq,
		})
	}
	return append(actions,
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: c.CharacterID},
		action.ZoneLayerCharacterMoveToAction{
			CharacterID: c.CharacterID, Walk: tilemap.NewWalk(c.Points),
		},
	)
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c ZoneLayerCharacterMoveToCommand) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(c.CharacterID))
	w.Uvarint(uint64(c.Seq))
	state.EncodeVecs(w, c.Points)
	return nil
}
