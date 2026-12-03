package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldZoneExitAddCommand asks the world to put an exit in a zone that leads to another: the area
// (in units) of FromZoneID that leads to ToZoneID, where a character comes out at Arrival.
type WorldZoneExitAddCommand struct {
	FromZoneID sim.StateID
	Area       state.Rect
	ToZoneID   sim.StateID
	Arrival    state.Vec
}

// decodeWorldZoneExitAddCommand reads what Encode wrote.
func decodeWorldZoneExitAddCommand(
	reader *binary.Reader, version codec.Version,
) (WorldZoneExitAddCommand, error) {
	command := WorldZoneExitAddCommand{FromZoneID: reader.Uint[sim.StateID]()}
	command.Area.Min = state.DecodeVec(reader, version)
	command.Area.Max = state.DecodeVec(reader, version)
	command.ToZoneID = reader.Uint[sim.StateID]()
	command.Arrival = state.DecodeVec(reader, version)
	return command, reader.Err()
}

func (WorldZoneExitAddCommand) ID() sim.CommandID { return WorldZoneExitAddCommandID }

func (command WorldZoneExitAddCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{action.WorldZoneExitAddAction(command)}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command WorldZoneExitAddCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.FromZoneID))
	command.Area.Min.Encode(writer)
	command.Area.Max.Encode(writer)
	writer.Uvarint(uint64(command.ToZoneID))
	command.Arrival.Encode(writer)
	return nil
}
