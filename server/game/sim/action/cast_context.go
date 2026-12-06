package action

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// CastContext is what a skill is told when a character casts it: who casts it, and on what: a
// character (TargetCharacterID), or a point (TargetPoint) for a skill that is aimed at a place, and
// the number that the client gave the cast (Seq, 0 for none). A skill makes the actions that it
// needs of it, and reads the target it is for.
type CastContext struct {
	CasterID          state.CharacterID
	TargetCharacterID state.CharacterID
	TargetPoint       state.Vec
	Seq               uint32
}

// resolveCharacterCast tells the player of the caster what became of its cast with the number seq:
// that it was dealt with in this tick, and the entities that it made, none when the skill did
// nothing. Each cast that has a number is told once, by the action that ends it: the cast when it
// does not reach the skill, or the action of the skill. A cast with no number, or whose caster is
// gone, is told nothing.
func resolveCharacterCast(
	zoneLayerState *zonelayerstate.State, casterID state.CharacterID, seq uint32,
	entityIDs ...state.EntityID,
) {
	if seq == 0 {
		return
	}
	if _, found := zoneLayerState.CharacterByID(casterID); !found {
		return
	}
	zoneLayerState.ResolveCharacterCommand(casterID, seq, entityIDs, 0)
}

// refuseCharacterCommand tells the player of the character that its command with the number seq
// was refused by an activity of the kind that the character does. A command with no number, or
// whose character is gone, is told nothing.
func refuseCharacterCommand(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, seq uint32,
	refusedBy state.ActivityKindID,
) {
	if seq == 0 {
		return
	}
	if _, found := zoneLayerState.CharacterByID(characterID); !found {
		return
	}
	zoneLayerState.ResolveCharacterCommand(characterID, seq, nil, refusedBy)
}
