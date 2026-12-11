package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSayCommand is the player making its character say a line over its head: the
// kind of line, and the number of the variant that the client picked.
type ZoneLayerCharacterSayCommand struct {
	CharacterID state.CharacterID
	Kind        state.BubbleKind
	Variant     uint32
}

// decodeZoneLayerCharacterSayCommand reads what Encode wrote.
func decodeZoneLayerCharacterSayCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSayCommand, error) {
	command := ZoneLayerCharacterSayCommand{
		CharacterID: reader.Uint[state.CharacterID](),
		Kind:        reader.Uint[state.BubbleKind](),
		Variant:     reader.Uint[uint32](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterSayCommand) ID() sim.CommandID { return ZoneLayerCharacterSayCommandID }

func (command ZoneLayerCharacterSayCommand) Translate() (
	actions []sim.Action[*zonelayerstate.State],
) {
	return []sim.Action[*zonelayerstate.State]{action.ZoneLayerCharacterSayAction{
		CharacterID: command.CharacterID, Kind: command.Kind, Variant: command.Variant,
	}}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterSayCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.Kind))
	writer.Uvarint(uint64(command.Variant))
	return nil
}
