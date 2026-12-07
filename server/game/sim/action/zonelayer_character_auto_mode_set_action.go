package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterAutoModeSetAction turns the auto mode of a character on, with the kinds of
// target and the groups of item that it picks up, or off (On false, which the actions that steer
// the character do with the other fields at their zero). Turned on from off, the place where the
// character is becomes its home, it has no focus, the mode goes into a new round, and the first
// ZoneLayerCharacterAutoModeRunAction of the round is set for the next tick. Turned on when it is
// on, only the choices change (the kinds of target, what it picks up). The ranges and the reaction
// of the mode are the ones that the character has (what it was made with), and it does nothing for
// a character that has no reaction.
type ZoneLayerCharacterAutoModeSetAction struct {
	CharacterID state.CharacterID
	On          bool
	TargetKinds state.AutoTargetKinds
	// PickupGroups, SkipOwnedSkillBooks and ItemsFirst are the choices of what it picks up and
	// of what comes first (state.AutoMode).
	PickupGroups        state.AutoPickupGroups
	SkipOwnedSkillBooks bool
	ItemsFirst          bool
}

// decodeZoneLayerCharacterAutoModeSetAction reads what Encode wrote.
func decodeZoneLayerCharacterAutoModeSetAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterAutoModeSetAction, error) {
	action := ZoneLayerCharacterAutoModeSetAction{
		CharacterID:         reader.Uint[state.CharacterID](),
		On:                  reader.Bool(),
		TargetKinds:         state.AutoTargetKinds(reader.Uint[uint8]()),
		PickupGroups:        state.AutoPickupGroups(reader.Uint8()),
		SkipOwnedSkillBooks: reader.Bool(),
		ItemsFirst:          reader.Bool(),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterAutoModeSetAction) ID() sim.ActionID {
	return ZoneLayerCharacterAutoModeSetActionID
}

func (action ZoneLayerCharacterAutoModeSetAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterAutoModeSetAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterAutoModeSetAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply changes the mode of the character.
func (action ZoneLayerCharacterAutoModeSetAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	character, ok := zoneLayerState.CharacterByID(action.CharacterID)
	body, found := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !ok || !found {
		return
	}
	auto := character.Auto()
	switch {
	case !action.On:
		if !auto.Enabled {
			return
		}
		auto.Enabled, auto.Focus = false, 0
		zoneLayerState.SetAutoMode(action.CharacterID, auto)
	case auto.ReactionTicks == 0:
		return
	case auto.Enabled:
		action.choose(&auto)
		zoneLayerState.SetAutoMode(action.CharacterID, auto)
	default:
		auto.Enabled, auto.Focus, auto.Home = true, 0, body.Position()
		action.choose(&auto)
		auto.Round++
		zoneLayerState.SetAutoMode(action.CharacterID, auto)
		registry.ToSelfAt(
			context.Tick+1,
			ZoneLayerCharacterAutoModeRunAction{CharacterID: action.CharacterID, Round: auto.Round},
		)
	}
}

// choose puts the choices of the action in the mode.
func (action ZoneLayerCharacterAutoModeSetAction) choose(auto *state.AutoMode) {
	auto.TargetKinds = action.TargetKinds
	auto.PickupGroups = action.PickupGroups
	auto.SkipOwnedSkillBooks = action.SkipOwnedSkillBooks
	auto.ItemsFirst = action.ItemsFirst
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterAutoModeSetAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Bool(action.On)
	writer.Uvarint(uint64(action.TargetKinds))
	writer.Uint8(uint8(action.PickupGroups))
	writer.Bool(action.SkipOwnedSkillBooks)
	writer.Bool(action.ItemsFirst)
}
