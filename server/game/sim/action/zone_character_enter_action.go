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

// zoneCharacterEnterActionArrival is the arrival position of a character that enters the world: it
// is not a tile, so the zonelayer puts the character at the spawn point of its map.
var zoneCharacterEnterActionArrival = state.Vec{X: -1, Y: -1}

// ZoneCharacterEnterAction puts a character that entered the world in a zonelayer of the zone: it
// sends the character it carries, with its health and skills as they were, to the first
// zonelayer that holds fewer characters than its capacity. It counts from what the zonelayers
// published, which may be a few ticks old, and does not wait for the zonelayer to answer. When
// there is no zonelayer with room it does nothing.
type ZoneCharacterEnterAction struct {
	Character zonelayerstate.Character
}

// decodeZoneCharacterEnterAction reads what Encode wrote.
func decodeZoneCharacterEnterAction(
	reader *binary.Reader, version codec.Version,
) (ZoneCharacterEnterAction, error) {
	character, err := zonelayerstate.DecodeCharacter(reader, version, SkillDecoder{})
	if err != nil {
		return ZoneCharacterEnterAction{}, err
	}
	action := ZoneCharacterEnterAction{Character: character}
	return action, reader.Err()
}

func (action ZoneCharacterEnterAction) ID() sim.ActionID { return ZoneCharacterEnterActionID }

func (action ZoneCharacterEnterAction) Priority() int16 { return PriorityIntent }

func (action ZoneCharacterEnterAction) Actor() any { return action.Character.CharacterID() }

// Clone returns the action with a clone of the character it holds.
func (action ZoneCharacterEnterAction) Clone() sim.Action[*zonestate.State] {
	action.Character = action.Character.Clone()
	return action
}

// Apply picks a zonelayer and sends it the character.
func (action ZoneCharacterEnterAction) Apply(
	_ *sim.Context, zoneState *zonestate.State, registry *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	for zoneLayerID, zoneLayerSlot := range zoneState.ZoneLayerSlots() {
		held := 0
		if layer, err := registry.Get[zonelayerstate.ReadOnlyZoneLayerState](
			zoneLayerID,
		); err == nil {
			held = layer.CharacterCount()
		}
		if held >= int(zoneLayerSlot.Capacity()) {
			continue
		}
		registry.Send(
			zoneLayerID,
			onfail.Drop{},
			ZoneLayerCharacterEnterAction{
				Character: action.Character, At: zoneCharacterEnterActionArrival,
			},
		)
		return
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneCharacterEnterAction) Encode(writer *binary.Writer) {
	action.Character.Encode(writer)
}
