package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldChatPrivateSendAction is a private message from one player to another. It is between
// players, not between characters (a character is not always played by a player), and it is the
// world that manages it: it records it and tells the clients, and no zone or zonelayer takes part.
type WorldChatPrivateSendAction struct {
	FromID state.PlayerID
	ToID   state.PlayerID
	Text   string
}

// decodeWorldChatPrivateSendAction reads what Encode wrote.
func decodeWorldChatPrivateSendAction(
	reader *binary.Reader, version codec.Version,
) (WorldChatPrivateSendAction, error) {
	action := WorldChatPrivateSendAction{
		FromID: reader.Uint[state.PlayerID](),
		ToID:   reader.Uint[state.PlayerID](),
		Text:   reader.String(),
	}
	return action, reader.Err()
}

func (action WorldChatPrivateSendAction) ID() sim.ActionID { return WorldChatPrivateSendActionID }

func (action WorldChatPrivateSendAction) Priority() int16 { return PriorityResolve }

func (action WorldChatPrivateSendAction) Actor() any { return action.FromID }

// Clone returns the action itself: it holds only values.
func (action WorldChatPrivateSendAction) Clone() sim.Action[*worldstate.State] {
	return action
}

// Apply records the message.
func (action WorldChatPrivateSendAction) Apply(
	context *sim.Context, worldState *worldstate.State, _ *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	worldState.SendPrivateMessage(
		worldstate.NewPrivateChatMessage(action.FromID, action.ToID, action.Text, context.Tick),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldChatPrivateSendAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.FromID))
	writer.Uvarint(uint64(action.ToID))
	writer.String(action.Text)
}
