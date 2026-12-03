package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// WorldPlayerJoinAction gives a player a character in the world, and puts it in the first zone that
// the world knows. The world gives the ID of the character, since it is the one that keeps what a
// character holds (R12), and it gives the player the one it has when the player joins again: so a
// player is never in the world twice, whatever the client says. The player is told with
// PlayerJoined either way. When the world knows no zone there is nowhere to enter, and nothing
// happens.
type WorldPlayerJoinAction struct {
	PlayerID state.PlayerID
	Name     string
	GroupID  state.GroupID // 0 for none
}

// decodeWorldPlayerJoinAction reads what Encode wrote.
func decodeWorldPlayerJoinAction(
	reader *binary.Reader, _ codec.Version,
) (WorldPlayerJoinAction, error) {
	action := WorldPlayerJoinAction{
		PlayerID: reader.Uint[state.PlayerID](), Name: reader.String(),
		GroupID: reader.Uint[state.GroupID](),
	}
	return action, reader.Err()
}

func (action WorldPlayerJoinAction) ID() sim.ActionID { return WorldPlayerJoinActionID }

func (action WorldPlayerJoinAction) Priority() int16 { return PriorityIntent }

func (action WorldPlayerJoinAction) Actor() any { return action.PlayerID }

// Clone returns the action itself: it holds only values.
func (action WorldPlayerJoinAction) Clone() sim.Action[*worldstate.State] { return action }

// Apply gives the player its character, and sends it to the zone when it is a new one. If the
// message cannot be delivered the world forgets the character again.
func (action WorldPlayerJoinAction) Apply(
	context *sim.Context, worldState *worldstate.State,
	registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	zones := worldState.ZoneIDs()
	if len(zones) == 0 {
		return
	}
	characterID, isNew := worldState.JoinPlayer(action.PlayerID, action.Name)
	if !isNew {
		return
	}
	template, defined := characterTemplateOf(state.SpeciesPerson, registry.Config(), 0)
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
	undo := sim.NewActionMessage(
		context.Self, onfail.Drop{}, WorldCharacterForgetAction{CharacterID: characterID},
	)
	registry.Send(
		zones[0], onfail.Compensate{With: undo}, ZoneCharacterEnterAction{Character: character},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldPlayerJoinAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.PlayerID))
	writer.String(action.Name)
	writer.Uvarint(uint64(action.GroupID))
}
