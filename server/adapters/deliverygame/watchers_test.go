package deliverygame_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

func theWatchers(
	t *testing.T, characterDirectory *deliverygame.CharacterDirectory,
	moved zonelayerevent.EntityMoved,
) []state.CharacterID {
	t.Helper()
	var ids []state.CharacterID
	for _, owner := range characterDirectory.WatchersOfMove(testkit.Layer1, moved) {
		if owner.IsGroup() {
			t.Fatalf("the owner %+v is a group, and no character here is in one", owner)
		}
		ids = append(ids, owner.Character)
	}
	slices.Sort(ids)
	return ids
}

func TestAMoveIsToldToTheCharactersThatSeeTheEntityAndEventsOfSightKeepThemUpToDate(
	t *testing.T,
) {
	d := deliverygame.NewCharacterDirectory()
	enter := func(id state.CharacterID, body state.EntityID, x int32) {
		d.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
			CharacterID: id, EntityID: body, Pos: state.Vec{X: x},
			Stats: state.CharacterStats{SightUnits: 500},
		})
	}
	enter(1, 10, 0)
	enter(2, 11, 400)
	move := zonelayerevent.EntityMoved{
		EntityID: 99, From: state.Vec{X: 100}, Path: state.Path{{X: 110}},
		FromFootprint: state.Footprint{{Min: state.Vec{X: 100}, Max: state.Vec{X: 100}}},
		Footprint:     state.Footprint{{Min: state.Vec{X: 110}, Max: state.Vec{X: 110}}},
	}
	if got := theWatchers(t, d, move); !slices.Equal(got, []state.CharacterID{1, 2}) {
		t.Fatalf("the first move is told to %v, want both that see it", got)
	}

	d.ApplyEvent(testkit.Layer1, zonelayerevent.EntityLeftSight{
		EntityID: 99, Owners: []state.SightOwner{state.SightOwnerOfCharacter(2)},
	})
	if got := theWatchers(t, d, move); !slices.Equal(got, []state.CharacterID{1}) {
		t.Fatalf("after the second left its sight the move is told to %v, want [1]", got)
	}
	d.ApplyEvent(testkit.Layer1, zonelayerevent.EntityEnteredSight{
		Entity: state.EntityView{ID: 99},
		Owners: []state.SightOwner{state.SightOwnerOfCharacter(2)},
	})
	if got := theWatchers(t, d, move); !slices.Equal(got, []state.CharacterID{1, 2}) {
		t.Fatalf("after the second saw it again the move is told to %v, want both", got)
	}

	// a character that enters sees what it sees: the watchers are made again
	enter(3, 12, 50)
	if got := theWatchers(t, d, move); !slices.Equal(got, []state.CharacterID{1, 2, 3}) {
		t.Fatalf("after a third entered the move is told to %v, want all three", got)
	}
}

func TestTheMoveOfABodyIsAlwaysToldToItsCharacter(t *testing.T) {
	d := deliverygame.NewCharacterDirectory()
	d.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
		CharacterID: 1, EntityID: 10, Pos: state.Vec{},
		Stats: state.CharacterStats{SightUnits: 100},
	})
	d.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
		CharacterID: 2, EntityID: 11, Pos: state.Vec{X: 5000},
		Stats: state.CharacterStats{SightUnits: 100},
	})
	moved := zonelayerevent.EntityMoved{
		EntityID: 11, From: state.Vec{X: 5000}, Path: state.Path{{X: 5010}},
	}
	if got := theWatchers(t, d, moved); !slices.Equal(got, []state.CharacterID{2}) {
		t.Fatalf("a body that no one sees is told to %v, want its own character", got)
	}
}
