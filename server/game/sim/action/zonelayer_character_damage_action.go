package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterDamageAction is what a skill of a caster does to a target: it finds the two
// characters when it runs, and takes health from the target by the attack of the caster, the
// scale that the skill asked for, in basis points, and the defense of the target, the attack and
// the defense that the kind of damage reads (damageStatsByKind, state.DamageOf). It is in
// the plan after the action that caused it and after the effects that may change it, and an
// effect that runs before it may change the stats or cancel it. It does nothing when the caster
// or the target is not in the zonelayer, and for a kind of damage that is none. A hit that leaves
// the target alive, whatever its damage, is followed by ZoneLayerCharacterHitTakenAction, and one
// that kills by ZoneLayerCharacterKillRewardGrantAction, for the caster.
type ZoneLayerCharacterDamageAction struct {
	CasterCharacterID, TargetCharacterID state.CharacterID
	// SkillID is the skill whose hit it is, which whoever sees the target is told
	SkillID                state.SkillID
	Kind                   DamageKind
	DamageScaleBasisPoints int32
}

// decodeZoneLayerCharacterDamageAction reads what Encode wrote.
func decodeZoneLayerCharacterDamageAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterDamageAction, error) {
	action := ZoneLayerCharacterDamageAction{
		CasterCharacterID:      reader.Uint[state.CharacterID](),
		TargetCharacterID:      reader.Uint[state.CharacterID](),
		SkillID:                reader.Uint[state.SkillID](),
		Kind:                   reader.Uint[DamageKind](),
		DamageScaleBasisPoints: reader.Int[int32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterDamageAction) ID() sim.ActionID {
	return ZoneLayerCharacterDamageActionID
}

func (action ZoneLayerCharacterDamageAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerCharacterDamageAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterDamageAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply hurts the target.
func (action ZoneLayerCharacterDamageAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	caster, found := zoneLayerState.CharacterByID(action.CasterCharacterID)
	target, targetFound := zoneLayerState.CharacterByID(action.TargetCharacterID)
	targetBody, hasBody := zoneLayerState.CharacterEntityByCharacterID(action.TargetCharacterID)
	statsOf, known := damageStatsByKind[action.Kind]
	if !found || !targetFound || !hasBody || !known || targetBody.Health() <= 0 {
		return
	}
	breakCharacterActivitiesByOtherAction(
		context, registry.Config(), zoneLayerState, action.TargetCharacterID,
	)
	attack, defense := statsOf(caster.FinalStats(context.Tick), target.FinalStats(context.Tick))
	damage := state.DamageOf(attack, action.DamageScaleBasisPoints, defense)
	died := zoneLayerState.DamageEntity(targetBody.ID(), damage, action.SkillID)
	if !died {
		// a hit that none of the health is lost to (no damage, or a character that lives on) is
		// still a hit that the character took
		plan.Append(ZoneLayerCharacterHitTakenAction{
			TargetCharacterID:   action.TargetCharacterID,
			AttackerCharacterID: action.CasterCharacterID,
		})
		return
	}
	if !target.Species().IsMonster() {
		respawnTick := state.TickAfter(
			uint64(playerRespawnSeconds.Get(registry.Config()))*1000, context.Tick,
			zoneLayerState.TickMs(),
		)
		registry.ToSelfAt(
			max(respawnTick, context.Tick+1),
			ZoneLayerCharacterRespawnAction{CharacterID: action.TargetCharacterID},
		)
	}
	spiritualQi, experience := killRewardOf(target, registry.Config())
	if spiritualQi+experience > 0 {
		plan.Append(ZoneLayerCharacterKillRewardGrantAction{
			KillerCharacterID: action.CasterCharacterID, SpiritualQi: spiritualQi,
			Experience: experience,
		})
	}
	// a monster that died stands with no health for this tick, and is replaced by its corpse, with
	// its loot dropped, in the next; a person that died stays where it is until it respawns
	// (ZoneLayerCharacterRespawnAction)
	if target.Species().IsMonster() {
		laying := ZoneLayerCharacterCorpseLayAction{CharacterID: action.TargetCharacterID}
		registry.ToSelfAt(context.Tick+1, laying)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterDamageAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CasterCharacterID))
	writer.Uvarint(uint64(action.TargetCharacterID))
	writer.Uvarint(uint64(action.SkillID))
	writer.Uvarint(uint64(action.Kind))
	writer.Varint(int64(action.DamageScaleBasisPoints))
}
