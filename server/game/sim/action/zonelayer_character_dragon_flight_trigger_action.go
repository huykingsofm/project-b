package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterDragonFlightTriggerAction is a character casting dragon flight at a point, with
// the skill that it owns, which it reads when it runs. It throws the projectile from where the
// body stands toward the point, keeps the skill with the tick at which it is ready again, and sets
// the projectile flying from the next tick (ZoneLayerProjectileEntityMoveAction). It does nothing
// when the character does not own the skill, has no body or no health, when the point is where
// the body stands (a line with no direction), and when the skill is not ready.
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

// Apply throws the projectile, or does nothing, and tells the cast what it made: the projectile,
// or nothing.
func (action ZoneLayerCharacterDragonFlightTriggerAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	projectileID, thrown := action.throw(context, zoneLayerState, registry)
	if !thrown {
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
		return
	}
	resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq, projectileID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterDragonFlightTriggerAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	action.TargetPoint.Encode(writer)
	writer.Uvarint(uint64(action.Seq))
}

// throw throws the projectile and sets its flight, and reports false when it does not: the caster
// is gone, dead, does not own dragon flight, aims at itself or waits for the cooldown.
func (action ZoneLayerCharacterDragonFlightTriggerAction) throw(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
) (state.EntityID, bool) {
	caster, found := zoneLayerState.CharacterByID(action.CharacterID)
	owned, owns := caster.SkillByID(DragonFlightSkillID)
	skill, isDragonFlight := owned.(DragonFlightSkill)
	body, hasBody := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !found || !owns || !isDragonFlight || !hasBody || caster.Health() <= 0 ||
		action.TargetPoint == body.Position() || skill.readyAtTick > context.Tick {
		return 0, false
	}
	zoneLayerState.SetCharacterSkill(action.CharacterID, skill.WithReadyAtTick(state.TickAfter(
		uint64(skill.cooldownMilliseconds), context.Tick, zoneLayerState.TickMs(),
	)))
	projectileID := zoneLayerState.AddProjectileEntity(
		DragonFlightSkillID, body.Position(), action.TargetPoint,
		skill.radiusUnits, skill.startUnits, skill.rangeUnits, skill.speedPerSecond,
	)
	registry.ToSelfAt(context.Tick+1, ZoneLayerProjectileEntityMoveAction{
		EntityID: projectileID, CasterCharacterID: action.CharacterID,
		DamageScaleBasisPoints: skill.damageScaleBasisPoints,
	})
	return projectileID, true
}
