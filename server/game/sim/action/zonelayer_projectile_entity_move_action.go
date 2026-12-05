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

// ZoneLayerProjectileEntityMoveAction flies a projectile one tick further and hits, with magic
// damage of the scale, each character that the stretch it flew touches (the body of the caster
// aside) and that it has not hit yet: a projectile goes through what it hits, and hits each once.
// It keeps the characters it has hit, and sets itself again for the next tick with them, until
// the projectile reaches the end of its range, where it takes the projectile out. The hits are
// ZoneLayerCharacterDamageAction, added to the plan behind it, in the order of the IDs of the
// characters. It does nothing when the projectile is not in the zonelayer.
type ZoneLayerProjectileEntityMoveAction struct {
	EntityID               state.EntityID
	CasterCharacterID      state.CharacterID
	DamageScaleBasisPoints int32
	HitCharacterIDs        []state.CharacterID
}

// decodeZoneLayerProjectileEntityMoveAction reads what Encode wrote.
func decodeZoneLayerProjectileEntityMoveAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerProjectileEntityMoveAction, error) {
	action := ZoneLayerProjectileEntityMoveAction{
		EntityID:               state.EntityID(reader.Uvarint()),
		CasterCharacterID:      reader.Uint[state.CharacterID](),
		DamageScaleBasisPoints: reader.Int[int32](),
	}
	count := reader.Uvarint()
	if reader.Err() != nil {
		return ZoneLayerProjectileEntityMoveAction{}, reader.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(reader.Left()) {
		return ZoneLayerProjectileEntityMoveAction{}, errors.New("action: more hits than bytes")
	}
	for range count {
		action.HitCharacterIDs = append(action.HitCharacterIDs, reader.Uint[state.CharacterID]())
	}
	return action, reader.Err()
}

func (action ZoneLayerProjectileEntityMoveAction) ID() sim.ActionID {
	return ZoneLayerProjectileEntityMoveActionID
}

func (action ZoneLayerProjectileEntityMoveAction) Priority() int16 { return PriorityResolve }

// Actor is nil: the projectile flies by itself, and no character does it.
func (action ZoneLayerProjectileEntityMoveAction) Actor() any { return nil }

// Clone returns the action with a copy of the characters that it has hit.
func (action ZoneLayerProjectileEntityMoveAction) Clone() sim.Action[*zonelayerstate.State] {
	action.HitCharacterIDs = slices.Clone(action.HitCharacterIDs)
	return action
}

// Apply flies the projectile, hits what it touches for the first time, and sets itself again or
// takes the projectile out.
func (action ZoneLayerProjectileEntityMoveAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	before, found := zoneLayerState.ProjectileEntityByID(action.EntityID)
	if !found {
		return
	}
	after, _ := zoneLayerState.AdvanceProjectileEntity(action.EntityID)
	hits := slices.Clone(action.HitCharacterIDs)
	for _, characterID := range zoneLayerState.CharacterIDsTouchedAlong(
		before.Origin(), before.Toward(), before.DistanceUnits(), after.DistanceUnits(),
		before.Radius(),
	) {
		if characterID == action.CasterCharacterID || slices.Contains(hits, characterID) {
			continue
		}
		hits = append(hits, characterID)
		plan.Append(ZoneLayerCharacterDamageAction{
			CasterCharacterID: action.CasterCharacterID, TargetCharacterID: characterID,
			SkillID: before.Flight().SkillID, Kind: MagicDamage,
			DamageScaleBasisPoints: action.DamageScaleBasisPoints,
		})
	}
	if after.Spent() {
		zoneLayerState.RemoveProjectileEntity(action.EntityID)
		return
	}
	action.HitCharacterIDs = hits
	registry.ToSelfAt(context.Tick+1, action)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerProjectileEntityMoveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.EntityID))
	writer.Uvarint(uint64(action.CasterCharacterID))
	writer.Varint(int64(action.DamageScaleBasisPoints))
	writer.Uvarint(uint64(len(action.HitCharacterIDs)))
	for _, id := range action.HitCharacterIDs {
		writer.Uvarint(uint64(id))
	}
}
