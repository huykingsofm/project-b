package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterPotentialResetAction is a player's character taking back its potential points:
// what they added to its base stats is taken off, exactly, and the points are given back.
type ZoneLayerCharacterPotentialResetAction struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterPotentialResetAction reads what Encode wrote.
func decodeZoneLayerCharacterPotentialResetAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterPotentialResetAction, error) {
	action := ZoneLayerCharacterPotentialResetAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action ZoneLayerCharacterPotentialResetAction) ID() sim.ActionID {
	return ZoneLayerCharacterPotentialResetActionID
}

func (action ZoneLayerCharacterPotentialResetAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterPotentialResetAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterPotentialResetAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply takes the stats off and gives the points back.
func (action ZoneLayerCharacterPotentialResetAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.CharacterID)
	progress := character.Progress()
	if !found || character.PlayerID() == 0 || progress.PotentialSpentPoints == 0 {
		return
	}
	stats := character.Stats().Minus(progress.PotentialAdded)
	progress.PotentialPoints += progress.PotentialSpentPoints
	progress.PotentialSpentPoints = 0
	progress.PotentialAdded = state.CharacterStats{}
	zoneLayerState.SetCharacterProgress(action.CharacterID, progress)
	zoneLayerState.SetCharacterStats(action.CharacterID, stats)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterPotentialResetAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}
