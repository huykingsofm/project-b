package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSayAction is a character saying a line over its head: its client picked the
// kind and the variant, and whoever sees the character is told (State.Say). A character that is
// dead may say it, and a character that says does not stop what it does. It does nothing for a
// character that has no body here, for a kind that is none, and for one that said a line less than
// playerSayMinIntervalMilliseconds ago.
type ZoneLayerCharacterSayAction struct {
	CharacterID state.CharacterID
	Kind        state.BubbleKind
	Variant     uint32
}

// decodeZoneLayerCharacterSayAction reads what Encode wrote.
func decodeZoneLayerCharacterSayAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSayAction, error) {
	action := ZoneLayerCharacterSayAction{
		CharacterID: reader.Uint[state.CharacterID](),
		Kind:        reader.Uint[state.BubbleKind](),
		Variant:     reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterSayAction) ID() sim.ActionID {
	return ZoneLayerCharacterSayActionID
}

func (action ZoneLayerCharacterSayAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterSayAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterSayAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply says the line.
func (action ZoneLayerCharacterSayAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	interval := uint64(playerSayMinIntervalMilliseconds.Get(registry.Config()))
	zoneLayerState.Say(
		action.CharacterID, action.Kind, action.Variant, context.Tick,
		state.TickAfter(interval, context.Tick, zoneLayerState.TickMs()),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterSayAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.Kind))
	writer.Uvarint(uint64(action.Variant))
}
