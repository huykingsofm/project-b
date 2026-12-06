package action

import (
	"errors"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerSkillEntityDragonFlightMoveAction flies the dragons of dragon flight one tick further
// (DragonFlightEntityDetail) and hits, with magic damage of the scale, each character that the
// stretch they flew touches (the body of the caster aside) and that they have not hit yet: the
// dragons go through what they hit, and hit each once. It keeps the characters they have hit, and
// sets itself again for the next tick with them, until the dragons reach the end of their range,
// where it takes them out. The hits are ZoneLayerCharacterDamageAction, added to the plan behind
// it, in the order of the IDs of the characters. It does nothing when the dragons are not in the
// zonelayer.
type ZoneLayerSkillEntityDragonFlightMoveAction struct {
	EntityID               state.EntityID
	CasterCharacterID      state.CharacterID
	DamageScaleBasisPoints int32
	HitCharacterIDs        []state.CharacterID
}

// decodeZoneLayerSkillEntityDragonFlightMoveAction reads what Encode wrote.
func decodeZoneLayerSkillEntityDragonFlightMoveAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerSkillEntityDragonFlightMoveAction, error) {
	action := ZoneLayerSkillEntityDragonFlightMoveAction{
		EntityID:               state.EntityID(reader.Uvarint()),
		CasterCharacterID:      reader.Uint[state.CharacterID](),
		DamageScaleBasisPoints: reader.Int[int32](),
	}
	count := reader.Uvarint()
	if reader.Err() != nil {
		return ZoneLayerSkillEntityDragonFlightMoveAction{}, reader.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(reader.Left()) {
		return ZoneLayerSkillEntityDragonFlightMoveAction{},
			errors.New("action: more hits than bytes")
	}
	for range count {
		action.HitCharacterIDs = append(action.HitCharacterIDs, reader.Uint[state.CharacterID]())
	}
	return action, reader.Err()
}

func (action ZoneLayerSkillEntityDragonFlightMoveAction) ID() sim.ActionID {
	return ZoneLayerSkillEntityDragonFlightMoveActionID
}

func (action ZoneLayerSkillEntityDragonFlightMoveAction) Priority() int16 { return PriorityResolve }

// Actor is nil: the dragons fly by themselves, and no character does it.
func (action ZoneLayerSkillEntityDragonFlightMoveAction) Actor() any { return nil }

// Clone returns the action with a copy of the characters that it has hit.
func (action ZoneLayerSkillEntityDragonFlightMoveAction) Clone() sim.Action[*zonelayerstate.State] {
	action.HitCharacterIDs = slices.Clone(action.HitCharacterIDs)
	return action
}

// Apply flies the dragons, hits what they touch for the first time, and sets itself again or takes
// them out.
func (action ZoneLayerSkillEntityDragonFlightMoveAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	dragons, found := zoneLayerState.SkillEntityByID(action.EntityID)
	before, isDragonFlight := dragons.Detail().(DragonFlightEntityDetail)
	if !found || !isDragonFlight {
		return
	}
	after := before.Advanced()
	zoneLayerState.ChangeSkillEntity(action.EntityID, after.Position(), dragons.Radius(), after)
	hits := slices.Clone(action.HitCharacterIDs)
	for _, characterID := range zoneLayerState.CharacterIDsTouchedAlong(
		before.Origin, before.Toward, before.DistanceUnits(), after.DistanceUnits(),
		before.RadiusUnits,
	) {
		if characterID == action.CasterCharacterID || slices.Contains(hits, characterID) {
			continue
		}
		hits = append(hits, characterID)
		plan.Append(ZoneLayerCharacterDamageAction{
			CasterCharacterID: action.CasterCharacterID, TargetCharacterID: characterID,
			SkillID: DragonFlightSkillID, Kind: MagicDamage,
			DamageScaleBasisPoints: action.DamageScaleBasisPoints,
		})
	}
	if after.Spent() {
		zoneLayerState.RemoveSkillEntity(action.EntityID)
		return
	}
	action.HitCharacterIDs = hits
	registry.ToSelfAt(context.Tick+1, action)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerSkillEntityDragonFlightMoveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.EntityID))
	writer.Uvarint(uint64(action.CasterCharacterID))
	writer.Varint(int64(action.DamageScaleBasisPoints))
	writer.Uvarint(uint64(len(action.HitCharacterIDs)))
	for _, id := range action.HitCharacterIDs {
		writer.Uvarint(uint64(id))
	}
}
