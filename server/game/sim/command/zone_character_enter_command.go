package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneCharacterEnterCommand asks to put a character in the world, in this zone.
type ZoneCharacterEnterCommand struct {
	Character zonelayerstate.Character
}

// decodeZoneCharacterEnterCommand reads what Encode wrote.
func decodeZoneCharacterEnterCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneCharacterEnterCommand, error) {
	character, err := zonelayerstate.DecodeCharacter(reader, version, action.SkillDecoder{})
	return ZoneCharacterEnterCommand{Character: character}, err
}

func (ZoneCharacterEnterCommand) ID() sim.CommandID { return ZoneCharacterEnterCommandID }

func (command ZoneCharacterEnterCommand) Translate() []sim.Action[*zonestate.State] {
	return []sim.Action[*zonestate.State]{
		action.ZoneCharacterEnterAction{Character: command.Character},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneCharacterEnterCommand) Encode(writer *binary.Writer) error {
	command.Character.Encode(writer)
	return nil
}
