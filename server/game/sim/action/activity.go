package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// The functions that a walk, an attack and every skill share to deal with the activities of a
// character: a library, not a framework. Each caller reads the tags of what runs and decides what
// it does itself; nothing here decides for it.

// characterActivityTagged is the first activity of the character that has the tag, and false when
// none has it.
func characterActivityTagged(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, tag ActivityTag,
) (zonelayerstate.RunningActivity, bool) {
	for _, running := range zoneLayerState.CharacterActivities(characterID) {
		if activityKindsByID[running.Activity.Kind()].tags.Has(tag) {
			return running, true
		}
	}
	return zonelayerstate.RunningActivity{}, false
}

// breakCharacterActivitiesTagged ends every activity of the character that has the tag, as broken
// (breakCharacterActivity).
func breakCharacterActivitiesTagged(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, tag ActivityTag,
) {
	for _, running := range zoneLayerState.CharacterActivities(characterID) {
		if activityKindsByID[running.Activity.Kind()].tags.Has(tag) {
			breakCharacterActivity(
				context, configuration, zoneLayerState, characterID, running.Number,
			)
		}
	}
}

// breakCharacterActivity ends the activity with the number as broken, and settles what it leaves
// (activityKind.whenBroken). It does nothing when the activity does not run.
func breakCharacterActivity(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, number uint64,
) {
	ended, ran := zoneLayerState.EndCharacterActivity(characterID, number, state.ActivityBroken)
	if !ran {
		return
	}
	if whenBroken := activityKindsByID[ended.Kind()].whenBroken; whenBroken != nil {
		whenBroken(context, configuration, zoneLayerState, characterID, ended)
	}
}

// beginCharacterMove is what a walk asks before it starts: an activity that roots the character
// refuses it, and its kind is returned; else every activity that a walk breaks ends, and 0 is
// returned.
func beginCharacterMove(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
) state.ActivityKindID {
	if rooted, found := characterActivityTagged(
		zoneLayerState, characterID, ActivityTagRooted,
	); found {
		return rooted.Activity.Kind()
	}
	breakCharacterActivitiesTagged(
		context, configuration, zoneLayerState, characterID, ActivityTagBrokenByMove,
	)
	return 0
}

// beginCharacterSkill is what a skill or an attack asks before it is cast: an activity that keeps
// the character busy refuses it, and its kind is returned; else every activity that a skill breaks
// ends, and 0 is returned.
func beginCharacterSkill(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
) state.ActivityKindID {
	if busy, found := characterActivityTagged(
		zoneLayerState, characterID, ActivityTagBusy,
	); found {
		return busy.Activity.Kind()
	}
	breakCharacterActivitiesTagged(
		context, configuration, zoneLayerState, characterID, ActivityTagBrokenBySkill,
	)
	return 0
}

// coolBrokenCharge gives the skill of the character percent of the cooldown of its formula, from
// the tick: what a charge that something broke leaves. It does nothing when the character no
// longer owns the skill.
func coolBrokenCharge(
	context *sim.Context, configuration config.ReadOnlySnapshot,
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, skillID state.SkillID,
	percent int32,
) {
	caster, found := zoneLayerState.CharacterByID(characterID)
	skill, owns := caster.SkillByID(skillID)
	if !found || !owns {
		return
	}
	cooldown := skillDefinitionsByID[skillID].cooldownMilliseconds(configuration, caster)
	zoneLayerState.SetCharacterSkill(characterID, skillReadyAfter(
		skill, partOfCooldown(cooldown, percent), context.Tick, zoneLayerState.TickMs(),
	))
}
