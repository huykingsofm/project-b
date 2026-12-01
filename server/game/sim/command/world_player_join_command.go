package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldPlayerJoinCommand asks to give a player a character in the world, with the name, in the
// group with the ID (0: in none).
type WorldPlayerJoinCommand struct {
	PlayerID state.PlayerID
	Name     string
	GroupID  state.GroupID
}

// decodeWorldPlayerJoinCommand reads what Encode wrote.
func decodeWorldPlayerJoinCommand(
	r *binary.Reader, _ codec.Version,
) (WorldPlayerJoinCommand, error) {
	c := WorldPlayerJoinCommand{
		PlayerID: r.Uint[state.PlayerID](), Name: r.String(), GroupID: r.Uint[state.GroupID](),
	}
	return c, r.Err()
}

func (WorldPlayerJoinCommand) ID() sim.CommandID { return WorldPlayerJoinCommandID }

func (c WorldPlayerJoinCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{
		action.WorldPlayerJoinAction{PlayerID: c.PlayerID, Name: c.Name, GroupID: c.GroupID},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c WorldPlayerJoinCommand) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(c.PlayerID))
	w.String(c.Name)
	w.Uvarint(uint64(c.GroupID))
	return nil
}
