package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// WorldPlayerCharacterCreateAction makes the character of a player that has none, and keeps it in
// the hidden engine until the player joins (WorldPlayerJoinAction): a new character comes into the
// world the way one that comes back does, at the spawn of the zone that the player chose to start
// in, since it stood in no zonelayer. The world gives the ID, since it keeps what a character holds
// (R12), and makes no second character for a player, whatever its client sends. The player is told
// with PlayerCharacterCreated. When the world has no hidden engine yet, or the look or the zone is
// not one that a player chooses from (the gateway refuses them before), nothing happens.
type WorldPlayerCharacterCreateAction struct {
	PlayerID  state.PlayerID
	Name      string
	GroupID   state.GroupID // 0 for none
	LookID    state.LookID
	StartZone int // the number of the zone, counted from 1
}

// decodeWorldPlayerCharacterCreateAction reads what Encode wrote.
func decodeWorldPlayerCharacterCreateAction(
	reader *binary.Reader, _ codec.Version,
) (WorldPlayerCharacterCreateAction, error) {
	action := WorldPlayerCharacterCreateAction{
		PlayerID: reader.Uint[state.PlayerID](), Name: reader.String(),
		GroupID: reader.Uint[state.GroupID](), LookID: reader.Uint[state.LookID](),
		StartZone: int(reader.Uvarint()),
	}
	return action, reader.Err()
}

func (action WorldPlayerCharacterCreateAction) ID() sim.ActionID {
	return WorldPlayerCharacterCreateActionID
}

func (action WorldPlayerCharacterCreateAction) Priority() int16 { return PriorityIntent }

func (action WorldPlayerCharacterCreateAction) Actor() any { return action.PlayerID }

// Clone returns the action itself: it holds only values.
func (action WorldPlayerCharacterCreateAction) Clone() sim.Action[*worldstate.State] {
	return action
}

// Apply makes the character and sends it to the hidden engine. If the message cannot be delivered
// the world forgets the character again.
func (action WorldPlayerCharacterCreateAction) Apply(
	context *sim.Context, worldState *worldstate.State,
	registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	hiddenID, zones := worldState.HiddenID(), worldState.ZoneIDs()
	if hiddenID == 0 || !isPlayerLook(action.LookID, registry.Config()) ||
		!isPlayerStartZone(action.StartZone, registry.Config()) || action.StartZone > len(zones) {
		return
	}
	characterID, isNew := worldState.CreateCharacterOfPlayer(action.PlayerID, action.Name)
	if !isNew {
		return
	}
	template, defined := characterTemplateOf(state.SpeciesPerson, 0, registry.Config(), 0)
	template.Name = action.Name
	character, err := zonelayerstate.NewCharacterOfTemplate(
		characterID, template, worldState.AddGroupIfMissing(action.GroupID), 0,
	)
	if !defined || err != nil {
		logging.Error(
			"the character of a player was not made", "player", action.PlayerID, "err", err,
		)
		worldState.ForgetCharacter(characterID)
		return
	}
	character.SetPlayerID(action.PlayerID)
	character.SetLookID(action.LookID)
	undo := sim.NewActionMessage(
		context.Self, onfail.Drop{}, WorldCharacterForgetAction{CharacterID: characterID},
	)
	registry.Send(hiddenID, onfail.Compensate{With: undo}, HiddenCharacterAddAction{
		Hidden: hiddenstate.HiddenCharacter{
			Character: character, From: hiddenstate.From{ZoneID: zones[action.StartZone-1]},
			HiddenAtUnixMilliseconds: worldState.UnixMsAt(context.Tick),
		},
	})
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldPlayerCharacterCreateAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.PlayerID))
	writer.String(action.Name)
	writer.Uvarint(uint64(action.GroupID))
	writer.Uvarint(uint64(action.LookID))
	writer.Uvarint(uint64(action.StartZone))
}
