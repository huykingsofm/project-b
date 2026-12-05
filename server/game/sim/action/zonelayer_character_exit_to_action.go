package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterExitToAction is a character taking the exit it stands in, to a zonelayer of the
// zone the exit leads to. The exit is optimistic: the character moves at once, when the zonelayer
// it is going to has room, and does not wait for that zonelayer to answer.
//
// The exit is an entity of the zone, chosen by its entity ID, and the zone is read from what it
// published. It looks at what is published, never at the other zonelayer itself: the state of the
// zone the exit leads to for its zonelayers and their capacity, and the state of each of those
// zonelayers for how many characters it holds. What it reads may be a few ticks old, so two
// characters that go at the same tick may both find room for one, and a zonelayer may hold a
// character more than its capacity for a moment. The first zonelayer, in the order the zone has
// them, that holds fewer characters than its capacity is the one that is chosen. When there is
// none, or anything it needs is not published, the character stays where it is and nothing happens.
type ZoneLayerCharacterExitToAction struct {
	CharacterID  state.CharacterID
	ExitEntityID state.EntityID
}

// decodeZoneLayerCharacterExitToAction reads what Encode wrote.
func decodeZoneLayerCharacterExitToAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterExitToAction, error) {
	characterID := reader.Uint[state.CharacterID]()
	exitEntityID, err := state.DecodeEntityID(reader)
	if err != nil {
		return ZoneLayerCharacterExitToAction{}, err
	}
	return ZoneLayerCharacterExitToAction{
		CharacterID: characterID, ExitEntityID: exitEntityID,
	}, reader.Err()
}

func (action ZoneLayerCharacterExitToAction) ID() sim.ActionID {
	return ZoneLayerCharacterExitToActionID
}

func (action ZoneLayerCharacterExitToAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterExitToAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterExitToAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply takes the character out and sends it to the zonelayer that has room.
func (action ZoneLayerCharacterExitToAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	standingCharacter, ok := zoneLayerState.CharacterByID(action.CharacterID)
	if !ok || standingCharacter.Health() <= 0 {
		return
	}
	here, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil {
		return
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	exit, found := here.ExitEntityByID(action.ExitEntityID)
	if !found || !exit.Contains(body.Position()) {
		return
	}
	there, err := registry.Get[zonestate.ReadOnlyZoneState](exit.ToZoneID())
	if err != nil {
		return
	}
	for zoneLayerID, zoneLayerSlot := range there.ZoneLayerSlots() {
		held := 0
		if layer, err := registry.Get[zonelayerstate.ReadOnlyZoneLayerState](
			zoneLayerID,
		); err == nil {
			held = layer.CharacterCount()
		}
		if held >= int(zoneLayerSlot.Capacity()) {
			continue
		}
		character, _ := zoneLayerState.RemoveCharacterEntityToMove(action.CharacterID)
		// its times are ticks of this zonelayer: it carries them as the milliseconds left
		character.Leave(context.Tick, zoneLayerState.TickMs())
		// If the message cannot be delivered the character is put back where it was, by the same
		// action that puts it anywhere.
		selfID, back := context.Self, body.Position()
		undo := sim.NewActionMessage(
			selfID, onfail.Drop{}, ZoneLayerCharacterEnterAction{Character: character, At: back},
		)
		registry.Send(
			zoneLayerID, onfail.Compensate{With: undo},
			ZoneLayerCharacterEnterAction{Character: character, At: exit.Arrival()},
		)
		return
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterExitToAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	action.ExitEntityID.Encode(writer)
}
