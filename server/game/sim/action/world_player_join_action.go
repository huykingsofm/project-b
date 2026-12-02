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
	r *binary.Reader, _ codec.Version,
) (WorldPlayerJoinAction, error) {
	a := WorldPlayerJoinAction{
		PlayerID: r.Uint[state.PlayerID](), Name: r.String(), GroupID: r.Uint[state.GroupID](),
	}
	return a, r.Err()
}

func (a WorldPlayerJoinAction) ID() sim.ActionID { return WorldPlayerJoinActionID }

func (a WorldPlayerJoinAction) Priority() int16 { return PriorityIntent }

func (a WorldPlayerJoinAction) Actor() any { return a.PlayerID }

// Clone returns the action itself: it holds only values.
func (a WorldPlayerJoinAction) Clone() sim.Action[*worldstate.State] { return a }

// Apply gives the player its character, and sends it to the zone when it is a new one. If the
// message cannot be delivered the world forgets the character again.
func (a WorldPlayerJoinAction) Apply(
	c *sim.Context, s *worldstate.State, r *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	zones := s.ZoneIDs()
	if len(zones) == 0 {
		return
	}
	characterID, isNew := s.JoinPlayer(a.PlayerID, a.Name)
	if !isNew {
		return
	}
	template, defined := characterTemplateOf(state.SpeciesPerson, r.Config(), 0)
	template.Name = a.Name
	character, err := zonelayerstate.NewCharacterOfTemplate(
		characterID, template, s.AddGroupIfMissing(a.GroupID), 0,
	)
	if !defined || err != nil {
		logging.Error("the character of a player was not made", "player", a.PlayerID, "err", err)
		s.ForgetCharacter(characterID)
		return
	}
	character.SetPlayerID(a.PlayerID)
	undo := sim.NewActionMessage(
		c.Self, onfail.Drop{}, WorldCharacterForgetAction{CharacterID: characterID},
	)
	r.Send(
		zones[0], onfail.Compensate{With: undo}, ZoneCharacterEnterAction{Character: character},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a WorldPlayerJoinAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.PlayerID))
	w.String(a.Name)
	w.Uvarint(uint64(a.GroupID))
}
