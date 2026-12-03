package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneChatSendAction is a message said in a zone. The zone records it and, for now, gives it to
// each of its zonelayers one by one (a ZoneLayerChatSendAction for each), with no action of its own
// to fan it out.
type ZoneChatSendAction struct {
	FromID state.CharacterID
	Text   string
}

// decodeZoneChatSendAction reads what Encode wrote.
func decodeZoneChatSendAction(
	reader *binary.Reader, version codec.Version,
) (ZoneChatSendAction, error) {
	action := ZoneChatSendAction{FromID: reader.Uint[state.CharacterID](), Text: reader.String()}
	return action, reader.Err()
}

func (action ZoneChatSendAction) ID() sim.ActionID { return ZoneChatSendActionID }

func (action ZoneChatSendAction) Priority() int16 { return PriorityResolve }

func (action ZoneChatSendAction) Actor() any { return action.FromID }

// Clone returns the action itself: it holds only values.
func (action ZoneChatSendAction) Clone() sim.Action[*zonestate.State] {
	return action
}

// Apply records the message and gives it to each zonelayer.
func (action ZoneChatSendAction) Apply(
	context *sim.Context, zoneState *zonestate.State,
	registry *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	zoneState.SendMessage(zonestate.NewChatMessage(action.FromID, action.Text, context.Tick))
	for zoneLayerID := range zoneState.ZoneLayerSlots() {
		registry.Send(
			zoneLayerID, onfail.Drop{},
			ZoneLayerChatSendAction{FromID: action.FromID, Text: action.Text},
		)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneChatSendAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.FromID))
	writer.String(action.Text)
}
