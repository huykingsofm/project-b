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
	SpawnerID   state.EntityID
	ZoneLayerID sim.StateID
	At          state.Vec
}

// decodeWorldCharacterCreateAction reads what Encode wrote.
func decodeWorldCharacterCreateAction(
	reader *binary.Reader, version codec.Version,
) (WorldCharacterCreateAction, error) {
	template, err := state.DecodeCharacterTemplate(reader, version, SkillDecoder{})
	if err != nil {
		return WorldCharacterCreateAction{}, err
	}
	action := WorldCharacterCreateAction{
		Template: template, Group: reader.Uint[state.GroupID](),
		SpawnerID:   reader.Uint[state.EntityID](),
		ZoneLayerID: reader.Uint[sim.StateID](), At: state.DecodeVec(reader, version),
	}
	return action, reader.Err()
}

func (action WorldCharacterCreateAction) ID() sim.ActionID { return WorldCharacterCreateActionID }

func (action WorldCharacterCreateAction) Priority() int16 { return PriorityIntent }

func (action WorldCharacterCreateAction) Actor() any { return nil }

// Clone returns the action with a template of its own.
func (action WorldCharacterCreateAction) Clone() sim.Action[*worldstate.State] {
	action.Template = action.Template.Clone()
	return action
}

// Apply gives the character an ID and sends it to the zonelayer.
func (action WorldCharacterCreateAction) Apply(
	_ *sim.Context, worldState *worldstate.State, registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	id := worldState.NewCharacterID()
	character, err := zonelayerstate.NewCharacterOfTemplate(
		id, action.Template, worldState.AddGroupIfMissing(action.Group), action.SpawnerID,
	)
	if err != nil {
		logging.Error(
			"the character of a template was not made", "template", action.Template.Name, "err",
			err,
		)
		return
	}
	registry.Send(
		action.ZoneLayerID, onfail.Drop{},
		ZoneLayerCharacterEnterAction{Character: character, At: action.At},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldCharacterCreateAction) Encode(writer *binary.Writer) {
	action.Template.Encode(writer)
	writer.Uvarint(uint64(action.Group))
	writer.Uvarint(uint64(action.SpawnerID))
	writer.Uvarint(uint64(action.ZoneLayerID))
	action.At.Encode(writer)
}
