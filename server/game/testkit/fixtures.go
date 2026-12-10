package testkit

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// What follows is for the tests of the engines that are retired while the game runs. The game
// retires none: no action of it retires a zonelayer. A test makes the zone do it with
// RetireLayerCommand, which stands in for the rule of a game. The zonelayers that are made while
// the game runs are made by the commands of the game itself (command.ZoneZoneLayerCreateCommand).

const (
	retireLayerCommandID sim.CommandID = 9_000_002
	retireLayerActionID  sim.ActionID  = 9_000_002
)

// RetireLayerCommand asks a zone to forget a zonelayer and the cluster to retire its engine.
type RetireLayerCommand struct{ Layer sim.StateID }

func decodeRetireLayerCommand(reader *binary.Reader, _ codec.Version) (RetireLayerCommand, error) {
	return RetireLayerCommand{Layer: reader.Uint[sim.StateID]()}, reader.Err()
}

func (RetireLayerCommand) ID() sim.CommandID { return retireLayerCommandID }

func (retireLayerCommand RetireLayerCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(retireLayerCommand.Layer))
	return nil
}

func (retireLayerCommand RetireLayerCommand) Translate() []sim.Action[*zonestate.State] {
	return []sim.Action[*zonestate.State]{RetireLayerAction{Layer: retireLayerCommand.Layer}}
}

// RetireLayerAction makes the zone forget a zonelayer and asks for its engine to be retired.
type RetireLayerAction struct{ Layer sim.StateID }

func decodeRetireLayerAction(reader *binary.Reader, _ codec.Version) (RetireLayerAction, error) {
	return RetireLayerAction{Layer: reader.Uint[sim.StateID]()}, reader.Err()
}

func (RetireLayerAction) ID() sim.ActionID { return retireLayerActionID }

func (RetireLayerAction) Priority() int16 { return 0 }

func (RetireLayerAction) Actor() any { return nil }

func (retireLayerAction RetireLayerAction) Apply(
	_ *sim.Context, state *zonestate.State, actionRegistry *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	if state.HasZoneLayer(retireLayerAction.Layer) {
		state.RemoveZoneLayer(retireLayerAction.Layer)
		actionRegistry.RequestRetireEngine(retireLayerAction.Layer, nil)
	}
}

func (retireLayerAction RetireLayerAction) Clone() sim.Action[*zonestate.State] {
	return retireLayerAction
}

func (retireLayerAction RetireLayerAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(retireLayerAction.Layer))
}
