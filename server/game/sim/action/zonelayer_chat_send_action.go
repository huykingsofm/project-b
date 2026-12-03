package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerChatSendAction is a message said in a zonelayer. A character says it to the zonelayer it
// is in, and a zone gives it to each of its zonelayers (ZoneChatSendAction).
type ZoneLayerChatSendAction struct {
	FromID state.CharacterID
	Text   string
}

// decodeZoneLayerChatSendAction reads what Encode wrote.
func decodeZoneLayerChatSendAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerChatSendAction, error) {
	action := ZoneLayerChatSendAction{
		FromID: reader.Uint[state.CharacterID](), Text: reader.String(),
	}
	return action, reader.Err()
}

func (action ZoneLayerChatSendAction) ID() sim.ActionID { return ZoneLayerChatSendActionID }

func (action ZoneLayerChatSendAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerChatSendAction) Actor() any { return action.FromID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerChatSendAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply records the message.
func (action ZoneLayerChatSendAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.SendMessage(
		zonelayerstate.NewChatMessage(action.FromID, action.Text, context.Tick),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerChatSendAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.FromID))
	writer.String(action.Text)
}
