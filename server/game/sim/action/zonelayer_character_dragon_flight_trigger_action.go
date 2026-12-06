package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterDragonFlightTriggerAction is a character casting dragon flight toward a point,
// with the skill that it owns, which it reads when it runs. When the character charges it already,
// this is the release: the charge ends, the skill is kept with the tick at which it is ready again,
// and the dragons (a SkillEntity with DragonFlightEntityDetail) fly from where the body stands
// toward the point, as far as the charge reached (dragonFlightChargedRangeUnits), from the next
// tick (ZoneLayerSkillEntityDragonFlightMoveAction); a release at the body itself sends them the
// way that the charge was pressed toward. Otherwise it is the press: it asks what the character
// does (beginCharacterSkill), and when nothing refuses it the character starts to charge
// (DragonFlightChargeActivity), which is broken when it is held too long
// (ZoneLayerCharacterDragonFlightChargeExpireAction). It does nothing when the character does not
// own the skill or has no body or no health, and a press does nothing when the point is where the
// body stands (a line with no direction) or when the skill is not ready.
type ZoneLayerCharacterDragonFlightTriggerAction struct {
	CharacterID state.CharacterID
	TargetPoint state.Vec
	Seq         uint32 // the number of the cast, told once what became of it
}

// decodeZoneLayerCharacterDragonFlightTriggerAction reads what Encode wrote.
func decodeZoneLayerCharacterDragonFlightTriggerAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterDragonFlightTriggerAction, error) {
	action := ZoneLayerCharacterDragonFlightTriggerAction{
		CharacterID: reader.Uint[state.CharacterID](),
		TargetPoint: state.DecodeVec(reader, version),
		Seq:         reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterDragonFlightTriggerAction) ID() sim.ActionID {
	return ZoneLayerCharacterDragonFlightTriggerActionID
}

func (action ZoneLayerCharacterDragonFlightTriggerAction) Priority() int16 {
	return PriorityIntent
}

func (action ZoneLayerCharacterDragonFlightTriggerAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (
	action ZoneLayerCharacterDragonFlightTriggerAction,
) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply sends the dragons of the charge that runs, starts a charge, or does nothing, and tells the
// cast what it made: the dragons, or nothing.
func (action ZoneLayerCharacterDragonFlightTriggerAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	configuration := registry.Config()
	caster, found := zoneLayerState.CharacterByID(action.CharacterID)
	skill, owns := caster.SkillByID(DragonFlightSkillID)
	body, hasBody := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !found || !owns || !hasBody || caster.Health() <= 0 {
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
		return
	}
	if charging, isCharging := characterActivityTagged(
		zoneLayerState, action.CharacterID, ActivityTagDragonFlight,
	); isCharging {
		dragonsID := action.release(context, configuration, zoneLayerState, registry, charging)
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq, dragonsID)
		return
	}
	if action.TargetPoint == body.Position() || skill.ReadyAtTick > context.Tick {
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
		return
	}
	if refusedBy := beginCharacterSkillKeepingWalk(
		context, configuration, zoneLayerState, action.CharacterID,
	); refusedBy != 0 {
		refuseCharacterCommand(zoneLayerState, action.CharacterID, action.Seq, refusedBy)
		return
	}
	holdEndTick := state.TickAfter(
		uint64(dragonFlightHoldMilliseconds.Get(configuration)), context.Tick,
		zoneLayerState.TickMs(),
	)
	number := zoneLayerState.StartCharacterActivity(action.CharacterID, DragonFlightChargeActivity{
		Toward: action.TargetPoint, StartTick: context.Tick, HoldEndTick: holdEndTick,
	}, action.TargetPoint)
	registry.ToSelfAt(max(holdEndTick, context.Tick+1),
		ZoneLayerCharacterDragonFlightChargeExpireAction{
			CharacterID: action.CharacterID, ActivityNumber: number,
		})
	resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterDragonFlightTriggerAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	action.TargetPoint.Encode(writer)
	writer.Uvarint(uint64(action.Seq))
}

// release ends the charge that runs, as finished, starts the cooldown and sends the dragons toward
// the point as far as the charge reached, and returns their entity.
func (action ZoneLayerCharacterDragonFlightTriggerAction) release(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
	charging zonelayerstate.RunningActivity,
) state.EntityID {
	charge, _ := charging.Activity.(DragonFlightChargeActivity)
	zoneLayerState.EndCharacterActivity(
		action.CharacterID, charging.Number, state.ActivityFinished,
	)
	caster, _ := zoneLayerState.CharacterByID(action.CharacterID)
	skill, _ := caster.SkillByID(DragonFlightSkillID)
	tickMs := zoneLayerState.TickMs()
	zoneLayerState.SetCharacterSkill(action.CharacterID, skillReadyAfter(
		skill, dragonFlightSkillDefinition.cooldownMilliseconds(configuration, caster),
		context.Tick, tickMs,
	))
	body, _ := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	toward := action.TargetPoint
	if toward == body.Position() {
		toward = charge.Toward
	}
	chargedMilliseconds := int64(context.Tick-charge.StartTick) * int64(tickMs)
	speed := dragonFlightSpeedPerSecond.Get(configuration)
	detail := DragonFlightEntityDetail{
		Origin: body.Position(), Toward: toward,
		StartUnits:  dragonFlightStartUnits.Get(configuration),
		RangeUnits:  dragonFlightChargedRangeUnits(configuration, chargedMilliseconds),
		RadiusUnits: dragonFlightRadiusUnits.Get(configuration), SpeedPerSecond: speed,
		UnitsPerTick: state.RoundedPerTick(speed, tickMs),
		BodyUnits:    dragonFlightBodyUnits.Get(configuration),
	}
	dragonsID := zoneLayerState.AddSkillEntity(
		DragonFlightSkillID, action.CharacterID, detail.Position(), detail.RadiusUnits, detail,
	)
	registry.ToSelfAt(context.Tick+1, ZoneLayerSkillEntityDragonFlightMoveAction{
		EntityID: dragonsID, CasterCharacterID: action.CharacterID,
		DamageScaleBasisPoints: dragonFlightDamageScaleBasisPoints.Get(configuration),
	})
	return dragonsID
}
