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

// WorldCharacterCreateAction makes a character from a template and sends it to a zonelayer, to a
// position: the world gives the ID of every character (R12), whoever it is for. It is how a monster
// is made by a spawner of a zonelayer, which asks the world for it; a person that joins is made by
// WorldPlayerJoinAction. The character is in the group, which the world keeps, and made by the
// spawner (0: none). When the message cannot be delivered the character is lost, and no one else
// holds its ID.
type WorldCharacterCreateAction struct {
	Template    state.CharacterTemplate
	Group       state.GroupID // 0 for none
	SpawnerID   state.SpawnerID
	ZoneLayerID sim.StateID
	At          state.Vec
}

// decodeWorldCharacterCreateAction reads what Encode wrote.
func decodeWorldCharacterCreateAction(
	r *binary.Reader, version codec.Version,
) (WorldCharacterCreateAction, error) {
	t, err := state.DecodeCharacterTemplate(r, version, SkillDecoder{})
	if err != nil {
		return WorldCharacterCreateAction{}, err
	}
	a := WorldCharacterCreateAction{
		Template: t, Group: r.Uint[state.GroupID](), SpawnerID: r.Uint[state.SpawnerID](),
		ZoneLayerID: r.Uint[sim.StateID](), At: state.DecodeVec(r, version),
	}
	return a, r.Err()
}

func (a WorldCharacterCreateAction) ID() sim.ActionID { return WorldCharacterCreateActionID }

func (a WorldCharacterCreateAction) Priority() int16 { return PriorityIntent }

func (a WorldCharacterCreateAction) Actor() any { return nil }

// Clone returns the action with a template of its own.
func (a WorldCharacterCreateAction) Clone() sim.Action[*worldstate.State] {
	a.Template = a.Template.Clone()
	return a
}

// Apply gives the character an ID and sends it to the zonelayer.
func (a WorldCharacterCreateAction) Apply(
	_ *sim.Context, s *worldstate.State, r *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	id := s.NewCharacterID()
	character, err := zonelayerstate.NewCharacterOfTemplate(
		id, a.Template, s.AddGroupIfMissing(a.Group), a.SpawnerID,
	)
	if err != nil {
		logging.Error(
			"the character of a template was not made", "template", a.Template.Name, "err", err,
		)
		return
	}
	r.Send(
		a.ZoneLayerID, onfail.Drop{},
		ZoneLayerCharacterEnterAction{Character: character, At: a.At},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a WorldCharacterCreateAction) Encode(w *binary.Writer) {
	a.Template.Encode(w)
	w.Uvarint(uint64(a.Group))
	w.Uvarint(uint64(a.SpawnerID))
	w.Uvarint(uint64(a.ZoneLayerID))
	a.At.Encode(w)
}
