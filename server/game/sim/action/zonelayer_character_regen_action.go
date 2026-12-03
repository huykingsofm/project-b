package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// regenAmount is the health that every living entity gets each time. It is 1 for now.
const regenAmount = 1

// ZoneLayerCharacterRegenAction gives a little health to every living entity, and sets itself again
// Every ticks after. It is how a zonelayer heals as time goes: one such action waits in the
// scheduler, and the zonelayer is made to heal by setting the first. Every 0 heals once.
type ZoneLayerCharacterRegenAction struct {
	Every uint64
}

// decodeZoneLayerCharacterRegenAction reads what Encode wrote.
func decodeZoneLayerCharacterRegenAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterRegenAction, error) {
	action := ZoneLayerCharacterRegenAction{Every: reader.Uvarint()}
	return action, reader.Err()
}

func (
	action ZoneLayerCharacterRegenAction,
) ID() sim.ActionID {
	return ZoneLayerCharacterRegenActionID
}

func (action ZoneLayerCharacterRegenAction) Priority() int16 { return PrioritySystem }

func (action ZoneLayerCharacterRegenAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterRegenAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply heals everyone and sets the action again.
func (action ZoneLayerCharacterRegenAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.HealAllEntities(regenAmount)
	if action.Every > 0 {
		registry.ToSelfAt(context.Tick+action.Every, action)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterRegenAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.Every)
}
