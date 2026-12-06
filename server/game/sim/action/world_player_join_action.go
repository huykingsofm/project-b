package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// WorldPlayerJoinAction brings the character of a player into the world, out of the hidden engine
// (HiddenCharacterShowAction): a new one at the spawn of the first zone, one that comes back at its
// zonelayer and its place. Nothing happens when the player does not play that character, and the
// hidden engine leaves alone a character that it does not hold: one that stands in a zonelayer
// already, when a second connection of the player joins.
type WorldPlayerJoinAction struct {
	PlayerID    state.PlayerID
	CharacterID state.CharacterID
}

// decodeWorldPlayerJoinAction reads what Encode wrote.
func decodeWorldPlayerJoinAction(
	reader *binary.Reader, _ codec.Version,
) (WorldPlayerJoinAction, error) {
	action := WorldPlayerJoinAction{
		PlayerID: reader.Uint[state.PlayerID](), CharacterID: reader.Uint[state.CharacterID](),
	}
	return action, reader.Err()
}

func (action WorldPlayerJoinAction) ID() sim.ActionID { return WorldPlayerJoinActionID }

func (action WorldPlayerJoinAction) Priority() int16 { return PriorityIntent }

func (action WorldPlayerJoinAction) Actor() any { return action.PlayerID }

// Clone returns the action itself: it holds only values.
func (action WorldPlayerJoinAction) Clone() sim.Action[*worldstate.State] { return action }

// Apply asks the hidden engine for the character, again until it takes the message.
func (action WorldPlayerJoinAction) Apply(
	_ *sim.Context, worldState *worldstate.State,
	registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	characterID, plays := worldState.CharacterOfPlayer(action.PlayerID)
	if !plays || characterID != action.CharacterID {
		logging.Warn("a player asked to join with a character that it does not play",
			"player", action.PlayerID, "character", action.CharacterID)
		return
	}
	hiddenID := worldState.HiddenID()
	if hiddenID == 0 {
		return
	}
	registry.Send(
		hiddenID, onfail.Retry{}, HiddenCharacterShowAction{CharacterID: action.CharacterID},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldPlayerJoinAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.PlayerID))
	writer.Uvarint(uint64(action.CharacterID))
}
