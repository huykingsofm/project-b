package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DragonFlightChargeActivity is a character that charges dragon flight while its player holds the
// key, from the tick StartTick, broken at the tick HoldEndTick when it is not cast before
// (dragonFlightHoldMilliseconds), aimed toward Toward when it was pressed: a release at the body
// itself, which gives no direction, sends the dragons that way. Only its own client draws the range
// as it grows: the others are told that it charges, and nothing more.
type DragonFlightChargeActivity struct {
	Toward                 state.Vec
	StartTick, HoldEndTick uint64
}

func decodeDragonFlightChargeActivity(
	reader *binary.Reader, version codec.Version,
) (state.Activity, error) {
	activity := DragonFlightChargeActivity{
		Toward: state.DecodeVec(reader, version), StartTick: reader.Uvarint(),
		HoldEndTick: reader.Uvarint(),
	}
	return activity, reader.Err()
}

func (DragonFlightChargeActivity) Kind() state.ActivityKindID {
	return DragonFlightChargeActivityKindID
}

// EndTick is when the charge is held too long, and is broken.
func (activity DragonFlightChargeActivity) EndTick() uint64 { return activity.HoldEndTick }

// Clone returns the activity itself: it holds only values.
func (activity DragonFlightChargeActivity) Clone() state.Activity { return activity }

// Encode writes the fields of the activity.
func (activity DragonFlightChargeActivity) Encode(writer *binary.Writer) {
	activity.Toward.Encode(writer)
	writer.Uvarint(activity.StartTick)
	writer.Uvarint(activity.HoldEndTick)
}

// Hash adds the fields of the activity to the hash.
func (activity DragonFlightChargeActivity) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(uint32(activity.Toward.X)))
	hasher.U64(uint64(uint32(activity.Toward.Y)))
	hasher.U64(activity.StartTick)
	hasher.U64(activity.HoldEndTick)
}

// settleBrokenDragonFlightCharge gives dragon flight the part of its cooldown that a broken charge
// leaves.
func settleBrokenDragonFlightCharge(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, _ state.Activity,
) {
	coolBrokenCharge(
		context, configuration, zoneLayerState, characterID, DragonFlightSkillID,
		dragonFlightBrokenCooldownPercent.Get(configuration),
	)
}
