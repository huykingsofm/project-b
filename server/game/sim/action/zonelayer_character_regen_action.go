package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

var (
	// zoneLayerRegenHealthUnits is the health, in units (a hundredth of a point), that every living
	// entity gets in each zonelayerRegenPeriodMilliseconds.
	zoneLayerRegenHealthUnits = config.NewVar[int](
		"zonelayer.regen.health_units", config.Range(0, 100_000_000),
	)
	// zoneLayerRegenStaminaUnits is the stamina, in units, that a character that walks gets in each
	// zonelayerRegenPeriodMilliseconds.
	zoneLayerRegenStaminaUnits = config.NewVar[int](
		"zonelayer.regen.stamina_units", config.Range(0, 100_000_000),
	)
	// zoneLayerRegenPeriodMilliseconds is the time in which an entity gets
	// zoneLayerRegenHealthUnits.
	zoneLayerRegenPeriodMilliseconds = config.NewVar[int](
		"zonelayer.regen.period_milliseconds", config.Range(1, 86_400_000),
	)
)

// ZoneLayerCharacterRegenAction gives some health to every living entity, and some stamina to every
// character that walks, and sets itself again
// Every ticks after. What it gives each time is the share of the rate of the configuration (the
// units in the period) that the Every ticks are, rounded up. It is how a zonelayer heals as time
// goes: one such action waits in the scheduler, and the zonelayer is made to heal by setting the
// first. Every 0 heals the units of a whole period once.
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
	units := int64(zoneLayerRegenHealthUnits.Get(registry.Config()))
	period := int64(zoneLayerRegenPeriodMilliseconds.Get(registry.Config()))
	span := period
	if action.Every > 0 {
		span = int64(action.Every) * state.LengthMs(zoneLayerState.TickMs())
	}
	zoneLayerState.HealAllEntities(int32((units*span + period - 1) / period))
	staminaUnits := int64(zoneLayerRegenStaminaUnits.Get(registry.Config()))
	zoneLayerState.RegenAllStamina(int32((staminaUnits*span + period - 1) / period))
	if action.Every > 0 {
		registry.ToSelfAt(context.Tick+action.Every, action)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterRegenAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.Every)
}
