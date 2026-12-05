package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldHiddenAddCommand asks for the hidden engine of the world, which holds the characters that no
// connection holds. The world file sends it when it makes the world.
type WorldHiddenAddCommand struct{}

// decodeWorldHiddenAddCommand reads what Encode wrote: nothing.
func decodeWorldHiddenAddCommand(
	reader *binary.Reader, _ codec.Version,
) (WorldHiddenAddCommand, error) {
	return WorldHiddenAddCommand{}, reader.Err()
}

func (WorldHiddenAddCommand) ID() sim.CommandID { return WorldHiddenAddCommandID }

func (command WorldHiddenAddCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{action.WorldHiddenAddAction{}}
}

// Encode writes the fields of the command: it has none.
func (command WorldHiddenAddCommand) Encode(_ *binary.Writer) error { return nil }
