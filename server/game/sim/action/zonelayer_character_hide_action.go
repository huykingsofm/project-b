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

// ZoneLayerCharacterHideAction takes a character that no connection holds out of the zonelayer
// and sends it to the hidden engine of the world (HiddenCharacterAddAction), with where it stood
// and the real time: its times go as the milliseconds left (zonelayer.Character.Leave), and the
// real time that passes until it is shown is taken off them. When the hidden engine does not take
// it, it is put back where it stood. A character that is dead is healed whole and comes back at
// the spawn of the zonelayer.
//
// A character that is not in the zonelayer is left alone: it may be on its way to another one. When
// the world has published no copy yet the action tries again at the next tick; a world with no
// hidden engine leaves the character where it is.
type ZoneLayerCharacterHideAction struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterHideAction reads what Encode wrote.
func decodeZoneLayerCharacterHideAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterHideAction, error) {
	action := ZoneLayerCharacterHideAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action ZoneLayerCharacterHideAction) ID() sim.ActionID {
	return ZoneLayerCharacterHideActionID
}

func (action ZoneLayerCharacterHideAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterHideAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterHideAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply takes the character out and sends it to the hidden engine.
func (action ZoneLayerCharacterHideAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	standing, ok := zoneLayerState.CharacterByID(action.CharacterID)
	if !ok {
		return
	}
	world, err := registry.Get[worldstate.ReadOnlyWorldState](zoneLayerState.WorldID())
	if err != nil {
		registry.ToSelf(action)
		return
	}
	if world.HiddenID() == 0 {
		logging.Error("the world has no hidden engine", "character", action.CharacterID)
		return
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	from := hiddenstate.From{
		ZoneID: zoneLayerState.ZoneID(), ZoneLayerID: context.Self, Position: body.Position(),
	}
	character, _ := zoneLayerState.RemoveCharacterEntityToMove(action.CharacterID)
	if standing.Health() <= 0 {
		character.SetHealth(standing.FinalStats(context.Tick).MaxHealth)
		from.Position = zoneCharacterEnterActionArrival
	}
	// its times are ticks of this zonelayer: it carries them as the milliseconds left
	character.Leave(context.Tick, zoneLayerState.TickMs())
	undo := sim.NewActionMessage(
		context.Self, onfail.Drop{},
		ZoneLayerCharacterEnterAction{Character: character, At: from.Position},
	)
	registry.Send(
		world.HiddenID(), onfail.Compensate{With: undo},
		HiddenCharacterAddAction{Hidden: hiddenstate.HiddenCharacter{
			Character: character, From: from,
			HiddenAtUnixMilliseconds: zoneLayerState.UnixMsAt(context.Tick),
		}},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterHideAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}
