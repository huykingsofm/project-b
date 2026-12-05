package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// HiddenCharacterShowAction lets a hidden character go back to the world, when its player is held
// again. The real time that passed since it was hidden, by the clock of the hidden engine, is
// taken off its times (zonelayer.Character.Elapse). It goes to the zonelayer it stood in, at its
// place, when that zonelayer is still there and has room by what it and its zone published;
// otherwise to the first zone of the world, which puts it at its spawn (ZoneCharacterEnterAction).
// When it is not taken, it is hidden again. A character that the engine does not hold is left
// alone.
type HiddenCharacterShowAction struct {
	CharacterID state.CharacterID
}

// decodeHiddenCharacterShowAction reads what Encode wrote.
func decodeHiddenCharacterShowAction(
	reader *binary.Reader, _ codec.Version,
) (HiddenCharacterShowAction, error) {
	action := HiddenCharacterShowAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action HiddenCharacterShowAction) ID() sim.ActionID { return HiddenCharacterShowActionID }

func (action HiddenCharacterShowAction) Priority() int16 { return PriorityIntent }

func (action HiddenCharacterShowAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action HiddenCharacterShowAction) Clone() sim.Action[*hiddenstate.State] { return action }

// Apply takes the character out, lets its time pass and sends it back to the world.
func (action HiddenCharacterShowAction) Apply(
	context *sim.Context, hiddenState *hiddenstate.State,
	registry *sim.ActionRegistry[*hiddenstate.State],
	_ *sim.Plan[*hiddenstate.State],
) {
	world, err := registry.Get[worldstate.ReadOnlyWorldState](hiddenState.WorldID())
	if err != nil {
		registry.ToSelf(action)
		return
	}
	hidden, ok := hiddenState.ShowCharacter(action.CharacterID)
	if !ok {
		return
	}
	character := hidden.Character.Clone()
	now := hiddenState.UnixMsAt(context.Tick)
	if now != 0 && hidden.HiddenAtUnixMilliseconds != 0 && now > hidden.HiddenAtUnixMilliseconds {
		character.Elapse(now - hidden.HiddenAtUnixMilliseconds)
	}
	// hidden again, it counts from now: the time until now is taken off already
	again := hiddenstate.HiddenCharacter{
		Character: character, From: hidden.From, HiddenAtUnixMilliseconds: now,
	}
	undo := sim.NewActionMessage(
		context.Self, onfail.Drop{}, HiddenCharacterAddAction{Hidden: again},
	)
	if hiddenCharacterShowActionHasRoom(registry, hidden.From.ZoneLayerID) {
		registry.Send(
			hidden.From.ZoneLayerID, onfail.Compensate{With: undo},
			ZoneLayerCharacterEnterAction{Character: character, At: hidden.From.Position},
		)
		return
	}
	zones := world.ZoneIDs()
	if len(zones) == 0 {
		hiddenState.HideCharacter(again)
		return
	}
	registry.Send(
		zones[0], onfail.Compensate{With: undo}, ZoneCharacterEnterAction{Character: character},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action HiddenCharacterShowAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}

// hiddenCharacterShowActionHasRoom reports whether the zonelayer is there and holds fewer
// characters than its capacity, by what it and its zone published.
func hiddenCharacterShowActionHasRoom(
	registry *sim.ActionRegistry[*hiddenstate.State], zoneLayerID sim.StateID,
) bool {
	layer, err := registry.Get[zonelayerstate.ReadOnlyZoneLayerState](zoneLayerID)
	if err != nil {
		return false
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](layer.ZoneID())
	if err != nil {
		return false
	}
	for id, slot := range zone.ZoneLayerSlots() {
		if id == zoneLayerID {
			return layer.CharacterCount() < int(slot.Capacity())
		}
	}
	return false
}
