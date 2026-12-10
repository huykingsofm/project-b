package state_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestTheSpeciesThatLeaveACorpseEachLeaveTheirOwnKindAndTheOthersLeaveNone(t *testing.T) {
	for species, want := range map[state.Species]state.KindID{
		state.SpeciesRabbit: state.RabbitCorpseKindID,
		state.SpeciesDeer:   state.DeerCorpseKindID,
	} {
		if kind, leaves := state.CorpseKindOf(species); !leaves || kind != want {
			t.Errorf("species %d leaves the kind %d (%t), want %d", species, kind, leaves, want)
		}
	}
	for _, species := range []state.Species{state.SpeciesPerson, state.SpeciesPig} {
		if _, leaves := state.CorpseKindOf(species); leaves {
			t.Errorf("species %d leaves a corpse, want none", species)
		}
	}
}
