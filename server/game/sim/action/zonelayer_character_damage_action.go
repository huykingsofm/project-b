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
// or the target is not in the zonelayer, and for a kind of damage that is none.
type ZoneLayerCharacterDamageAction struct {
	CasterCharacterID, TargetCharacterID state.CharacterID
	Kind                                 DamageKind
	DamageScaleBasisPoints               int32
}

// decodeZoneLayerCharacterDamageAction reads what Encode wrote.
func decodeZoneLayerCharacterDamageAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterDamageAction, error) {
	action := ZoneLayerCharacterDamageAction{
		CasterCharacterID:      reader.Uint[state.CharacterID](),
		TargetCharacterID:      reader.Uint[state.CharacterID](),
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
	if !found || !targetFound || !hasBody || !known {
		return
	}
	attack, defense := statsOf(caster.FinalStats(context.Tick), target.FinalStats(context.Tick))
	damage := state.DamageOf(attack, action.DamageScaleBasisPoints, defense)
	if !zoneLayerState.DamageEntity(targetBody.ID(), damage) {
		return
	}
	// a monster that died leaves the zonelayer, its corpse lies there for a while and its loot is
	// dropped around where it died; a person that died stays where it is
	corpseID, removeAt, laid, wasMonster := zoneLayerState.ReplaceMonsterWithCorpse(
		targetBody.ID(), context.Tick,
	)
	if laid {
		registry.ToSelfAt(removeAt, ZoneLayerCorpseEntityRemoveAction{EntityID: corpseID})
	}
	if wasMonster {
		plan.Append(ZoneLayerCharacterLootDropAction{
			Species: target.Species(), At: targetBody.Position(),
		})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterDamageAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CasterCharacterID))
	writer.Uvarint(uint64(action.TargetCharacterID))
	writer.Uvarint(uint64(action.Kind))
	writer.Varint(int64(action.DamageScaleBasisPoints))
}
