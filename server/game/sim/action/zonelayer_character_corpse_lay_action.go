package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterCorpseLayAction replaces a monster that died with its corpse and drops its
// loot, the tick after the damage that killed it: for that one tick the monster stands with no
// health, takes no more damage, and the clients show it fall. The corpse lies for the corpse time
// of the monster (ZoneLayerCorpseEntityRemoveAction), and the loot goes around where it lay
// (ZoneLayerCharacterLootDropAction). It does nothing for a character that is not in the zonelayer
// or that has health again.
type ZoneLayerCharacterCorpseLayAction struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterCorpseLayAction reads what Encode wrote.
func decodeZoneLayerCharacterCorpseLayAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterCorpseLayAction, error) {
	action := ZoneLayerCharacterCorpseLayAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action ZoneLayerCharacterCorpseLayAction) ID() sim.ActionID {
	return ZoneLayerCharacterCorpseLayActionID
}

func (action ZoneLayerCharacterCorpseLayAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerCharacterCorpseLayAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterCorpseLayAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply lays the corpse, sets its removal and drops the loot.
func (action ZoneLayerCharacterCorpseLayAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.CharacterID)
	body, hasBody := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !found || !hasBody || body.Health() > 0 {
		return
	}
	at := body.Position()
	corpseID, removeAt, laid, wasMonster := zoneLayerState.ReplaceMonsterWithCorpse(
		body.ID(), context.Tick,
	)
	if laid {
		registry.ToSelfAt(removeAt, ZoneLayerCorpseEntityRemoveAction{EntityID: corpseID})
	}
	if wasMonster {
		plan.Append(ZoneLayerCharacterLootDropAction{
			Species: character.Species(), Form: character.FormID(), At: at,
		})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterCorpseLayAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}
