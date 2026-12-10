package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterPotentialSpendAction is a player's character spending potential points on a
// group of stats (`potential.groups`): each point adds what the group says to the base stats, and
// what was added is kept (CharacterProgress.PotentialAdded) so that a reset takes exactly that
// off. It does nothing when the group is none, the points are none or more than the character has,
// or the sight would pass the farthest that a character sees.
type ZoneLayerCharacterPotentialSpendAction struct {
	CharacterID state.CharacterID
	GroupName   string
	Points      uint32
}

// decodeZoneLayerCharacterPotentialSpendAction reads what Encode wrote.
func decodeZoneLayerCharacterPotentialSpendAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterPotentialSpendAction, error) {
	action := ZoneLayerCharacterPotentialSpendAction{
		CharacterID: reader.Uint[state.CharacterID](), GroupName: reader.String(),
		Points: reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterPotentialSpendAction) ID() sim.ActionID {
	return ZoneLayerCharacterPotentialSpendActionID
}

func (action ZoneLayerCharacterPotentialSpendAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterPotentialSpendAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterPotentialSpendAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply adds the stats of the points.
func (action ZoneLayerCharacterPotentialSpendAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.CharacterID)
	group, known := potentialGroupsVar.Get(registry.Config()).groupNamed(action.GroupName)
	progress := character.Progress()
	if !found || character.PlayerID() == 0 || !known || action.Points == 0 ||
		action.Points > progress.PotentialPoints {
		return
	}
	added := group.statsOfPoints(action.Points)
	stats := character.Stats().Plus(added)
	if stats.SightUnits > zonelayerstate.MaxSightUnits {
		return
	}
	progress.PotentialPoints -= action.Points
	progress.PotentialSpentPoints += action.Points
	progress.PotentialAdded = progress.PotentialAdded.Plus(added)
	zoneLayerState.SetCharacterProgress(action.CharacterID, progress)
	zoneLayerState.SetCharacterStats(action.CharacterID, stats)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterPotentialSpendAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.String(action.GroupName)
	writer.Uvarint(uint64(action.Points))
}
