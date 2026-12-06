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
// the move ends. It ends what a walk breaks, unless something roots the character. The client
// works out the points; the server steps straight toward each. A client that predicts the move
// gives it a number, Seq, and is told in which tick it took effect, or what refused it (0 is no
// number).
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
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterAutoModeSetAction{CharacterID: command.CharacterID},
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: command.CharacterID},
		action.ZoneLayerCharacterMoveToAction{
			CharacterID: command.CharacterID, Walk: tilemap.NewWalk(command.Points),
			Seq: command.Seq,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterMoveToCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.Seq))
	state.EncodeVecs(writer, command.Points)
	return nil
}
