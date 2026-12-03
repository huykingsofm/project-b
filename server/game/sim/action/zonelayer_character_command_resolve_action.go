package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterCommandResolveAction tells the player of a character that its command, which
// has the number Seq that the client gave it, took effect in this tick. A command that a client
// can predict makes it first, and the client keeps what it predicted of the command from this tick
// on, or puts it right. It runs before the intents (PriorityOrder), in the tick that the command is
// taken in, and it never sets itself again.
type ZoneLayerCharacterCommandResolveAction struct {
	CharacterID state.CharacterID
	Seq         uint32
}

// decodeZoneLayerCharacterCommandResolveAction reads what Encode wrote.
func decodeZoneLayerCharacterCommandResolveAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterCommandResolveAction, error) {
	action := ZoneLayerCharacterCommandResolveAction{
		CharacterID: reader.Uint[state.CharacterID](), Seq: reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterCommandResolveAction) ID() sim.ActionID {
	return ZoneLayerCharacterCommandResolveActionID
}

func (action ZoneLayerCharacterCommandResolveAction) Priority() int16 { return PriorityOrder }

func (action ZoneLayerCharacterCommandResolveAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterCommandResolveAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply tells the character, when it is in the zonelayer.
func (action ZoneLayerCharacterCommandResolveAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if _, ok := zoneLayerState.CharacterByID(action.CharacterID); !ok {
		return
	}
	zoneLayerState.ResolveCharacterCommand(action.CharacterID, action.Seq, nil)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterCommandResolveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.Seq))
}
