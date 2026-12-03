package command

import (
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
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterMoveToCommand, error) {
	command := ZoneLayerCharacterMoveToCommand{
		CharacterID: reader.Uint[state.CharacterID](), Seq: reader.Uint[uint32](),
	}
	points, err := state.DecodeVecs(reader, version)
	command.Points = points
	if err != nil {
		return command, err
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterMoveToCommand) ID() sim.CommandID {
	return ZoneLayerCharacterMoveToCommandID
}

func (command ZoneLayerCharacterMoveToCommand) Translate() []sim.Action[*zonelayerstate.State] {
	actions := make([]sim.Action[*zonelayerstate.State], 0, 4)
	actions = append(
		actions, action.ZoneLayerCharacterAutoModeSetAction{CharacterID: command.CharacterID},
	)
	if command.Seq != 0 {
		actions = append(actions, action.ZoneLayerCharacterCommandResolveAction{
			CharacterID: command.CharacterID, Seq: command.Seq,
		})
	}
	return append(actions,
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: command.CharacterID},
		action.ZoneLayerCharacterMoveToAction{
			CharacterID: command.CharacterID, Walk: tilemap.NewWalk(command.Points),
		},
	)
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterMoveToCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.Seq))
	state.EncodeVecs(writer, command.Points)
	return nil
}
