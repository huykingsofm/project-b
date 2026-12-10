package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterKillRewardGrantAction is what the character whose hit killed another is given:
// spiritual qi, in units, by the step of the ladder that the victim was at, and the experience that
// the species of the victim gives (ZoneLayerCharacterDamageAction appends it with both worked out).
// It does nothing when the killer is not in the zonelayer.
type ZoneLayerCharacterKillRewardGrantAction struct {
	KillerCharacterID state.CharacterID
	SpiritualQi       uint32
	Experience        uint32
}

// killRewardOf is what whoever kills the character is given, by the configuration: the qi of the
// step it is at, and the experience of its species. A species with neither gives nothing.
func killRewardOf(
	victim zonelayerstate.Character, configuration config.ReadOnlySnapshot,
) (spiritualQi, experience uint32) {
	definition, defined := characterDefinitionsBySpecies[victim.Species()]
	if !defined {
		return 0, 0
	}
	progress := victim.Progress()
	spiritualQi = definition.cultivation.ladder.Get(configuration).
		qiWhenKilledAt(progress.MajorRealm, progress.MinorRealm)
	return spiritualQi, uint32(definition.cultivation.experienceWhenKilled.Get(configuration))
}

// decodeZoneLayerCharacterKillRewardGrantAction reads what Encode wrote.
func decodeZoneLayerCharacterKillRewardGrantAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterKillRewardGrantAction, error) {
	action := ZoneLayerCharacterKillRewardGrantAction{
		KillerCharacterID: reader.Uint[state.CharacterID](),
		SpiritualQi:       reader.Uint[uint32](),
		Experience:        reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterKillRewardGrantAction) ID() sim.ActionID {
	return ZoneLayerCharacterKillRewardGrantActionID
}

func (action ZoneLayerCharacterKillRewardGrantAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerCharacterKillRewardGrantAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterKillRewardGrantAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply gives the killer the qi and the experience.
func (action ZoneLayerCharacterKillRewardGrantAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	raiseCharacterProgress(
		zoneLayerState, action.KillerCharacterID, action.SpiritualQi, action.Experience,
		registry.Config(),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterKillRewardGrantAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.KillerCharacterID))
	writer.Uvarint(uint64(action.SpiritualQi))
	writer.Uvarint(uint64(action.Experience))
}
