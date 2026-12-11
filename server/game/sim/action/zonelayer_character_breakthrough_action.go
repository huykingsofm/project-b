package action

import (
	"errors"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterBreakthroughAction is a character that climbs by breakthrough trying to go up
// a step of its ladder with the pills that its player put in (a stack named twice gives two
// pills): the chance is the base of its step, its enlightenment, the qi it has above what the step
// asks and the pills (breakthroughNumbers.breakthroughChance), and it is drawn at once from the
// generator of the tick. Whether it goes through or not, the pills are used up and the character
// waits the cooldown of the step before it tries again. A success takes the qi and the surplus off
// and reaches the next step with its stats; a failure takes half of the surplus off, and for a
// step that reaches a major realm, a part of the greatest health, which may kill the character.
// It does nothing when the character is dead, climbs by itself, is at the last step, still waits,
// has too little qi, names more pills than the most, names a stack that it does not hold (as many
// times as it holds it), or, as a mortal, names a pill that is not of the first level.
type ZoneLayerCharacterBreakthroughAction struct {
	CharacterID state.CharacterID
	Pills       []state.InventoryItemID
}

// decodeZoneLayerCharacterBreakthroughAction reads what Encode wrote.
func decodeZoneLayerCharacterBreakthroughAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterBreakthroughAction, error) {
	action := ZoneLayerCharacterBreakthroughAction{CharacterID: reader.Uint[state.CharacterID]()}
	count := reader.Uvarint()
	if reader.Err() != nil {
		return ZoneLayerCharacterBreakthroughAction{}, reader.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(reader.Left()) {
		return ZoneLayerCharacterBreakthroughAction{}, errors.New("action: more pills than bytes")
	}
	for range count {
		action.Pills = append(action.Pills, reader.Uint[state.InventoryItemID]())
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterBreakthroughAction) ID() sim.ActionID {
	return ZoneLayerCharacterBreakthroughActionID
}

func (action ZoneLayerCharacterBreakthroughAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterBreakthroughAction) Actor() any { return action.CharacterID }

// Clone returns a copy that shares its pills with nothing.
func (action ZoneLayerCharacterBreakthroughAction) Clone() sim.Action[*zonelayerstate.State] {
	action.Pills = slices.Clone(action.Pills)
	return action
}

// Apply tries the breakthrough.
func (action ZoneLayerCharacterBreakthroughAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.CharacterID)
	body, hasBody := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	definition, defined := characterDefinitionsBySpecies[character.Species()]
	if !found || !hasBody || !defined || character.Health() <= 0 {
		return
	}
	configuration := registry.Config()
	if state.ClimbKind(definition.cultivation.climbsBy.Get(configuration)) !=
		state.ClimbByBreakthrough {
		return
	}
	ladder := definition.cultivation.ladder.Get(configuration)
	progress := character.Progress()
	step, onLadder := ladder.stepAt(progress.MajorRealm, progress.MinorRealm)
	reached, gained, hasNext := ladder.advance(progress)
	numbers := breakthroughNumbersOf(configuration)
	if !onLadder || !hasNext || progress.BreakthroughReadyTick > context.Tick ||
		progress.SpiritualQi < uint32(step.QiToGoUp) || len(action.Pills) > numbers.pillsAtMost {
		return
	}
	pillLevels, usable := pillLevelsOf(character, action.Pills, progress.MajorRealm == 0)
	if !usable {
		return
	}
	if _, taken := zoneLayerState.TakeCharacterItems(action.CharacterID, action.Pills); !taken {
		return
	}
	breakCharacterActivitiesByOtherAction(
		context, configuration, zoneLayerState, action.CharacterID,
	)
	chance := numbers.breakthroughChance(BreakthroughAttempt{
		BaseBasisPoints: step.BreakthroughBaseBasisPoints,
		Enlightenment:   character.FinalStats(context.Tick).Enlightenment,
		Qi:              progress.SpiritualQi, QiToGoUp: uint32(step.QiToGoUp),
		Level: reached.MajorRealm, MinorStepsEntered: reached.MinorRealm, PillLevels: pillLevels,
	})
	success := context.Rand.IntN(basisPointsWhole) < chance
	progress.BreakthroughReadyTick = state.TickAfter(
		uint64(step.BreakthroughCooldownMilliseconds), context.Tick, zoneLayerState.TickMs(),
	)
	reachesMajorRealm := reached.MajorRealm != progress.MajorRealm
	if success {
		reached.SpiritualQi = 0
		reached.BreakthroughReadyTick = progress.BreakthroughReadyTick
		zoneLayerState.SetCharacterProgress(action.CharacterID, reached)
		zoneLayerState.SetCharacterStats(
			action.CharacterID, character.Stats().Plus(statsOfNames(gained)),
		)
	} else {
		surplus := progress.SpiritualQi - uint32(step.QiToGoUp)
		progress.SpiritualQi -= surplus - surplus/2
		zoneLayerState.SetCharacterProgress(action.CharacterID, progress)
		if reachesMajorRealm {
			lost := int64(body.MaxHealth()) * int64(numbers.failureHealthBasisPoints) /
				basisPointsWhole
			if zoneLayerState.DamageEntity(body.ID(), int32(lost), 0) {
				setRespawnOfPerson(context, registry, zoneLayerState, action.CharacterID)
			}
		}
	}
	zoneLayerState.TellBreakthroughResult(action.CharacterID, success)
	if success {
		zoneLayerState.ShowCharacterEffect(action.CharacterID, state.EffectBreakthroughSuccess)
	} else {
		zoneLayerState.ShowCharacterEffect(action.CharacterID, state.EffectBreakthroughFailure)
	}
}

// pillLevelsOf are the levels of the pills that the stacks name, one for each time a stack is
// named, and whether every one is a breakthrough pill that the character may use: a mortal uses
// only a pill of the first level.
func pillLevelsOf(
	character zonelayerstate.Character, pills []state.InventoryItemID, mortal bool,
) ([]uint8, bool) {
	levels := make([]uint8, 0, len(pills))
	inventory := character.Inventory()
	for _, id := range pills {
		index, held := inventory.SlotIndexOf(id)
		if !held {
			return nil, false
		}
		slot, _ := inventory.Slot(index)
		kind := itemKindsByID[slot.ItemID()]
		if kind.group != state.BreakthroughPillItemGroup || (mortal && kind.pillLevel != 1) {
			return nil, false
		}
		levels = append(levels, kind.pillLevel)
	}
	return levels, true
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterBreakthroughAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(len(action.Pills)))
	for _, pill := range action.Pills {
		writer.Uvarint(uint64(pill))
	}
}
