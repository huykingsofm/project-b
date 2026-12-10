package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterRunSetAction is a player's character going in the run gait (Run), or in the
// walk gait, as the player holds Shift or lets it go. A character with stamina that has less than
// runStartStaminaUnits of it does not start to run. The character of no player is left as it is: a
// monster takes its gait by what it does. The player is told of the command with the number Seq (0
// for none) in the tick that it was dealt with, so that the client works out the walk of the ticks
// after it at the speed of the new gait.
type ZoneLayerCharacterRunSetAction struct {
	CharacterID state.CharacterID
	Run         bool
	Seq         uint32
}

// decodeZoneLayerCharacterRunSetAction reads what Encode wrote.
func decodeZoneLayerCharacterRunSetAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterRunSetAction, error) {
	action := ZoneLayerCharacterRunSetAction{
		CharacterID: reader.Uint[state.CharacterID](),
		Run:         reader.Bool(),
		Seq:         reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterRunSetAction) ID() sim.ActionID {
	return ZoneLayerCharacterRunSetActionID
}

func (action ZoneLayerCharacterRunSetAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterRunSetAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterRunSetAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply sets the gait.
func (action ZoneLayerCharacterRunSetAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	character, ok := zoneLayerState.CharacterByID(action.CharacterID)
	if !ok || character.PlayerID() == 0 {
		return
	}
	gait := state.GaitWalk
	if action.Run {
		gait = state.GaitRun
	}
	zoneLayerState.SetCharacterGait(
		action.CharacterID, gait, int32(runStartStaminaUnits.Get(registry.Config())),
	)
	resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterRunSetAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Bool(action.Run)
	writer.Uvarint(uint64(action.Seq))
}
