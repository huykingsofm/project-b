package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterRunSetCommand is the player holding the key of the run (Run), or letting it
// go. Seq is its number (0 for none), by which the player is told in which tick it took effect.
type ZoneLayerCharacterRunSetCommand struct {
	CharacterID state.CharacterID
	Run         bool
	Seq         uint32
}

// decodeZoneLayerCharacterRunSetCommand reads what Encode wrote.
func decodeZoneLayerCharacterRunSetCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterRunSetCommand, error) {
	command := ZoneLayerCharacterRunSetCommand{
		CharacterID: reader.Uint[state.CharacterID](),
		Run:         reader.Bool(),
		Seq:         reader.Uint[uint32](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterRunSetCommand) ID() sim.CommandID {
	return ZoneLayerCharacterRunSetCommandID
}

func (command ZoneLayerCharacterRunSetCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterRunSetAction{
			CharacterID: command.CharacterID, Run: command.Run, Seq: command.Seq,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterRunSetCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Bool(command.Run)
	writer.Uvarint(uint64(command.Seq))
	return nil
}
