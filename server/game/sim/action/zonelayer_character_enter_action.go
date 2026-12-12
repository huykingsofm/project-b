package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterEnterAction puts a character in the zonelayer: gives it a body at a position.
// It is the one way in: a character that enters the world, a character that comes through an exit
// (ZoneLayerCharacterExitToAction), and a character that is put back after it could not go, all
// arrive this way.
//
// Its times (when its skills are ready, the ends of its modifiers) come as the milliseconds left
// (zonelayer.Character.Leave) and become ticks of this zonelayer, and it sets the end of each
// modifier that ends (ZoneLayerCharacterModifierExpireAction).
//
// It needs the map, to see whether the body fits at the position and where the spawn point is, and
// reads it from the state of the zone. The character is in the message and nowhere else, so when
// the zone has not published its state yet the action tries again in the next tick.
type ZoneLayerCharacterEnterAction struct {
	Character zonelayerstate.Character
	At        state.Vec
}

// decodeZoneLayerCharacterEnterAction reads what Encode wrote.
func decodeZoneLayerCharacterEnterAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterEnterAction, error) {
	character, err := zonelayerstate.DecodeCharacter(reader, version)
	if err != nil {
		return ZoneLayerCharacterEnterAction{}, err
	}
	action := ZoneLayerCharacterEnterAction{
		Character: character, At: state.DecodeVec(reader, version),
	}
	return action, reader.Err()
}

func (
	action ZoneLayerCharacterEnterAction,
) ID() sim.ActionID {
	return ZoneLayerCharacterEnterActionID
}

func (action ZoneLayerCharacterEnterAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerCharacterEnterAction) Actor() any { return action.Character.CharacterID() }

// Clone returns the action with a clone of the character it holds.
func (action ZoneLayerCharacterEnterAction) Clone() sim.Action[*zonelayerstate.State] {
	action.Character = action.Character.Clone()
	return action
}

// Apply gives the character a body.
func (action ZoneLayerCharacterEnterAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if _, held := zoneLayerState.CharacterByID(action.Character.CharacterID()); held {
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil {
		registry.ToSelf(action)
		return
	}
	// the state changes the skills of the character it is given, and the action is shared with
	// the message that holds it: the state is given a copy, whose times, carried as the
	// milliseconds left, become ticks of this zonelayer
	character := action.Character.Clone()
	character.Arrive(context.Tick, zoneLayerState.TickMs())
	at := action.At
	tiles := zone.TileMap().WithOccupancy(zoneLayerState.Occupancy())
	species := action.Character.Species()
	if species != state.SpeciesTownsfolk &&
		!tiles.FreeForBody(at, character.FinalStats(context.Tick).Radius) {
		if species.IsMonster() {
			// a monster is made at a place that was chosen for it, and is not put at the spawn
			// point
			zoneLayerState.DropPendingMonster(action.Character.SpawnerID())
			return
		}
		at = tiles.SpawnPosition()
	}
	character.SetAutoHome(at)
	zoneLayerState.AddCharacterEntity(character, at)
	for _, modifier := range character.Modifiers() {
		if modifier.ExpiresAtTick != 0 {
			registry.ToSelfAt(modifier.ExpiresAtTick, ZoneLayerCharacterModifierExpireAction{
				CharacterID: character.CharacterID(), ModifierID: modifier.ID,
			})
		}
	}
	if character.Way().Walks() {
		// the townsfolk that were made together do not all set out in the same tick
		reaction := uint64(townsfolkReactionTicks.Get(registry.Config()))
		registry.ToSelfAt(
			context.Tick+1+uint64(character.CharacterID())%reaction,
			ZoneLayerTownsfolkWalkAction{CharacterID: character.CharacterID()},
		)
	}
	if auto := character.Auto(); auto.Enabled && auto.ReactionTicks > 0 {
		// the characters that were made together do not all react in the same tick
		first := 1 + uint64(character.CharacterID())%uint64(auto.ReactionTicks)
		registry.ToSelfAt(
			context.Tick+first, ZoneLayerCharacterAutoModeRunAction{
				CharacterID: character.CharacterID(), Round: auto.Round,
			},
		)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterEnterAction) Encode(writer *binary.Writer) {
	action.Character.Encode(writer)
	action.At.Encode(writer)
}
