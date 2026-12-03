package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterShieldGrantCommand gives a character a shield. A skill or an item sends it in a
// game; here it is the command that stands for them.
type ZoneLayerCharacterShieldGrantCommand struct {
	CharacterID state.CharacterID
	Duration    uint64
}

// decodeZoneLayerCharacterShieldGrantCommand reads what Encode wrote.
func decodeZoneLayerCharacterShieldGrantCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterShieldGrantCommand, error) {
	command := ZoneLayerCharacterShieldGrantCommand{
		CharacterID: reader.Uint[state.CharacterID](), Duration: reader.Uvarint(),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterShieldGrantCommand) ID() sim.CommandID {
	return ZoneLayerCharacterShieldGrantCommandID
}

func (
	command ZoneLayerCharacterShieldGrantCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterShieldGrantAction{
			CharacterID: command.CharacterID, Duration: command.Duration,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterShieldGrantCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(command.Duration)
	return nil
}
