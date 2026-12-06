package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// ZoneLayerCharacterHitTakenAction is what follows a hit that a character took and lived through,
// whatever damage it did (ZoneLayerCharacterDamageAction appends it): the hit is counted, and the
// character leaves its form when one of the transitions of the form says so
// (formTriggersByKind), and then reacts as its auto mode says (hitReactionsByKind), in the form it
// is in by then. It does nothing for a character that is not in the zonelayer or has no health.
type ZoneLayerCharacterHitTakenAction struct {
	TargetCharacterID, AttackerCharacterID state.CharacterID
}

// decodeZoneLayerCharacterHitTakenAction reads what Encode wrote.
func decodeZoneLayerCharacterHitTakenAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterHitTakenAction, error) {
	action := ZoneLayerCharacterHitTakenAction{
		TargetCharacterID:   reader.Uint[state.CharacterID](),
		AttackerCharacterID: reader.Uint[state.CharacterID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterHitTakenAction) ID() sim.ActionID {
	return ZoneLayerCharacterHitTakenActionID
}

func (action ZoneLayerCharacterHitTakenAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerCharacterHitTakenAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterHitTakenAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply counts the hit, changes the form when a transition says so, and makes the reaction.
func (action ZoneLayerCharacterHitTakenAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if zoneLayerState.RecordCharacterHitTaken(action.TargetCharacterID) == 0 {
		return
	}
	action.changeForm(zoneLayerState, registry)
	character, found := zoneLayerState.CharacterByID(action.TargetCharacterID)
	if !found {
		return
	}
	hitReactionsByKind[character.Auto().HitReaction](
		context, zoneLayerState, registry, action.TargetCharacterID, action.AttackerCharacterID,
	)
}

// changeForm puts the character in the form of the first transition of its form that has come.
func (action ZoneLayerCharacterHitTakenAction) changeForm(
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.TargetCharacterID)
	if !found {
		return
	}
	definition, defined := formDefinitionOf(character.Species(), character.FormID())
	if !defined {
		logging.Warn("action: a character is in a form that its species has not",
			"character", action.TargetCharacterID, "species", character.Species(),
			"form", character.FormID())
		return
	}
	configuration := registry.Config()
	for _, transition := range definition.transitions {
		if !formTriggersByKind[transition.kind](character, transition.limitOf(configuration)) {
			continue
		}
		template, made := characterTemplateOf(
			character.Species(), transition.to, configuration, zoneLayerState.TickMs(),
		)
		if !made {
			logging.Warn("action: a transition leads to a form that its species has not",
				"species", character.Species(), "form", transition.to)
			return
		}
		zoneLayerState.ChangeCharacterForm(action.TargetCharacterID, template)
		return
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterHitTakenAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.TargetCharacterID))
	writer.Uvarint(uint64(action.AttackerCharacterID))
}
