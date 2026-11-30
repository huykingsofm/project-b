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
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterCommandResolveAction, error) {
	a := ZoneLayerCharacterCommandResolveAction{
		CharacterID: r.Uint[state.CharacterID](), Seq: r.Uint[uint32](),
	}
	return a, r.Err()
}

func (a ZoneLayerCharacterCommandResolveAction) ID() sim.ActionID {
	return ZoneLayerCharacterCommandResolveActionID
}

func (a ZoneLayerCharacterCommandResolveAction) Priority() int16 { return PriorityOrder }

func (a ZoneLayerCharacterCommandResolveAction) Actor() any { return a.CharacterID }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerCharacterCommandResolveAction) Clone() sim.Action[*zonelayerstate.State] {
	return a
}

// Apply tells the character, when it is in the zonelayer.
func (a ZoneLayerCharacterCommandResolveAction) Apply(
	_ *sim.Context, s *zonelayerstate.State, _ *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if _, ok := s.CharacterByID(a.CharacterID); !ok {
		return
	}
	s.ResolveCharacterCommand(a.CharacterID, a.Seq, nil)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterCommandResolveAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
	w.Uvarint(uint64(a.Seq))
}
