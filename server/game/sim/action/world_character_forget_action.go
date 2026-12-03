package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldCharacterForgetAction forgets a character: its inventory, with the items in it, and the
// player that played it, who is told. It is a message from a zonelayer that took the character out
// of the world for good: the items of a character and who plays it belong to the world (R12), so
// the world is the one that lets them go.
type WorldCharacterForgetAction struct {
	CharacterID state.CharacterID
}

// decodeWorldCharacterForgetAction reads what Encode wrote.
func decodeWorldCharacterForgetAction(
	reader *binary.Reader, _ codec.Version,
) (WorldCharacterForgetAction, error) {
	action := WorldCharacterForgetAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action WorldCharacterForgetAction) ID() sim.ActionID {
	return WorldCharacterForgetActionID
}

func (action WorldCharacterForgetAction) Priority() int16 { return PriorityResolve }

func (action WorldCharacterForgetAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action WorldCharacterForgetAction) Clone() sim.Action[*worldstate.State] { return action }

// Apply forgets the character, and does nothing for one that the world does not know.
func (action WorldCharacterForgetAction) Apply(
	_ *sim.Context, worldState *worldstate.State, _ *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	worldState.ForgetCharacter(action.CharacterID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldCharacterForgetAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}
