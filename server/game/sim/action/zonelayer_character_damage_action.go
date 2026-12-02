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
// scale that the skill asked for, in basis points, and the defense of the target
// (state.DamageOf). It is in
// the plan after the action that caused it and after the effects that may change it, and an
// effect that runs before it may change the stats or cancel it. It does nothing when the caster
// or the target is not in the zonelayer.
type ZoneLayerCharacterDamageAction struct {
	CasterCharacterID, TargetCharacterID state.CharacterID
	DamageScaleBasisPoints               int32
}

// decodeZoneLayerCharacterDamageAction reads what Encode wrote.
func decodeZoneLayerCharacterDamageAction(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterDamageAction, error) {
	a := ZoneLayerCharacterDamageAction{
		CasterCharacterID:      r.Uint[state.CharacterID](),
		TargetCharacterID:      r.Uint[state.CharacterID](),
		DamageScaleBasisPoints: r.Int[int32](),
	}
	return a, r.Err()
}

func (a ZoneLayerCharacterDamageAction) ID() sim.ActionID {
	return ZoneLayerCharacterDamageActionID
}

func (a ZoneLayerCharacterDamageAction) Priority() int16 { return PriorityResolve }

func (a ZoneLayerCharacterDamageAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerCharacterDamageAction) Clone() sim.Action[*zonelayerstate.State] {
	return a
}

// Apply hurts the target.
func (a ZoneLayerCharacterDamageAction) Apply(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	caster, found := s.CharacterByID(a.CasterCharacterID)
	target, targetFound := s.CharacterByID(a.TargetCharacterID)
	targetBody, hasBody := s.CharacterEntityByCharacterID(a.TargetCharacterID)
	if !found || !targetFound || !hasBody {
		return
	}
	damage := state.DamageOf(
		caster.Stats().Attack, a.DamageScaleBasisPoints, target.Stats().Defense,
	)
	if !s.DamageEntity(targetBody.ID(), damage) {
		return
	}
	// a monster that died leaves the zonelayer, and its corpse lies there for a while; a person
	// that died stays where it is
	if corpseID, removeAt, laid, _ := s.ReplaceMonsterWithCorpse(targetBody.ID(), c.Tick); laid {
		r.ToSelfAt(removeAt, ZoneLayerCorpseEntityRemoveAction{EntityID: corpseID})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterDamageAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CasterCharacterID))
	w.Uvarint(uint64(a.TargetCharacterID))
	w.Varint(int64(a.DamageScaleBasisPoints))
}
