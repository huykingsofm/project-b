package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterShieldGrantAction is a standing action: it stands in the plan at every tick, by
// setting itself for the next tick, until its time is up or it has blocked a damage. In each tick
// it runs in the modifier band, before the damage lands, finds the damage in the plan through the
// plan's index by ID, and cancels the first damage that is aimed at the entity of its character. It
// is the pattern that every effect that changes an action it was not written for follows.
type ZoneLayerCharacterShieldGrantAction struct {
	CharacterID state.CharacterID
	Duration    uint64 // for how many ticks it stands, counted from the first tick it runs

	started bool
	until   uint64
}

// decodeZoneLayerCharacterShieldGrantAction reads what Encode wrote.
func decodeZoneLayerCharacterShieldGrantAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterShieldGrantAction, error) {
	action := ZoneLayerCharacterShieldGrantAction{
		CharacterID: reader.Uint[state.CharacterID](),
		Duration:    reader.Uvarint(),
		started:     reader.Bool(),
		until:       reader.Uvarint(),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterShieldGrantAction) ID() sim.ActionID {
	return ZoneLayerCharacterShieldGrantActionID
}

func (action ZoneLayerCharacterShieldGrantAction) Priority() int16 { return PriorityModifier }

func (action ZoneLayerCharacterShieldGrantAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterShieldGrantAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply blocks the first damage that is aimed at the character, or stands again next tick.
func (action ZoneLayerCharacterShieldGrantAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	if !action.started {
		action.started, action.until = true, context.Tick+action.Duration
	}
	if context.Tick >= action.until {
		return
	}
	if _, ok := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID); !ok {
		return
	}
	damages := plan.FindByID[ZoneLayerCharacterDamageAction](ZoneLayerCharacterDamageActionID)
	for entry, damage := range damages {
		if entry.Status() == sim.EntryPending && damage.TargetCharacterID == action.CharacterID {
			plan.Cancel(entry)
			return
		}
	}
	registry.ToSelf(action)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterShieldGrantAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(action.Duration)
	writer.Bool(action.started)
	writer.Uvarint(action.until)
}
