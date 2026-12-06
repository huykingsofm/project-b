package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// hitReactionsByKind is what a character does when it is hit, by the kind that its auto mode says:
// a new kind is a new entry (R0). A reaction is given the character that was hit and the one that
// hit it.
var hitReactionsByKind = map[state.HitReactionKind]func(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	hitCharacterID, attackerCharacterID state.CharacterID,
){
	state.HitReactionNone: func(
		*sim.Context, *zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State],
		state.CharacterID, state.CharacterID,
	) {
	},
	state.HitReactionFlee: fleeFromAttacker,
}

// fleeFromAttacker alarms the character for AlarmTicks ticks from now, with the place where the
// attacker is: a hit while it is alarmed starts the alarm again, from where the attacker is now
// (ZoneLayerCharacterAutoModeRunAction runs it away). It does nothing when the attacker has no body
// in the zonelayer, or the mode has no alarm.
func fleeFromAttacker(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	hitCharacterID, attackerCharacterID state.CharacterID,
) {
	character, found := zoneLayerState.CharacterByID(hitCharacterID)
	attacker, attackerFound := zoneLayerState.CharacterEntityByCharacterID(attackerCharacterID)
	auto := character.Auto()
	if !found || !attackerFound || auto.AlarmTicks == 0 {
		return
	}
	zoneLayerState.StartCharacterAlarm(
		hitCharacterID, attacker.Position(), context.Tick+uint64(auto.AlarmTicks),
	)
}
