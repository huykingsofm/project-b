package zonelayer_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

var fullStats = state.CharacterStats{
	MaxHealth: 100, MaxEnergy: 60, PhysicalAttack: 7, WalkSpeedPerSecond: 3,
	SightUnits: 800, Radius: 12, Luck: 5,
}

func aCharacterOfGroup(
	t *testing.T, id state.CharacterID, group state.Group, progress state.CharacterProgress,
) zonelayer.Character {
	t.Helper()
	character, err := zonelayer.NewCharacterOfTemplate(id, state.CharacterTemplate{
		Name: "c", Stats: fullStats, QiFromMajorRealm: 1,
	}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	character.SetGroup(group)
	character.SetProgress(progress)
	return character
}

func eventsOf[E event.Event](events []any) []E {
	var found []E
	for _, e := range events {
		if typed, ok := e.(E); ok {
			found = append(found, typed)
		}
	}
	return found
}

func takenEvents(zoneLayerState *zonelayer.State) []any {
	var all []any
	for _, e := range zoneLayerState.TakeEvents() {
		all = append(all, e)
	}
	return all
}

func viewedByCharacter(id uint64) state.Tags {
	return state.Tags{}.WithTag(state.Tag{Kind: state.CharacterTagKind, ID: id})
}

func TestWhatACharacterKnowsIsToldToEachOfThoseWhoMayKnowIt(t *testing.T) {
	group := state.Group{ID: 4, ShareStats: state.StatLuck}
	zoneLayerState := newState()
	first := aCharacterOfGroup(t, 1, group, state.CharacterProgress{MajorRealm: 1, Level: 3})
	zoneLayerState.AddCharacterEntity(first, state.Vec{X: 2000, Y: 2000})
	zoneLayerState.TakeEvents()
	second := aCharacterOfGroup(t, 2, group, state.CharacterProgress{MajorRealm: 2})
	zoneLayerState.AddCharacterEntity(second, state.Vec{X: 9000, Y: 9000})
	events := takenEvents(zoneLayerState)

	entered := eventsOf[event.CharacterEntered](events)
	if len(entered) != 1 || entered[0].Stats != fullStats.Only(state.PublicStats) {
		t.Fatalf("everyone is told %+v, want the public stats only", entered)
	}
	own := eventsOf[event.CharacterOwnChanged](events)
	if len(own) != 1 || own[0].CharacterID != 2 || own[0].Stats != fullStats ||
		own[0].Progress.MajorRealm != 2 {
		t.Fatalf("the character is told %+v, want all it knows", own)
	}
	told := eventsOf[event.CharacterGroupChanged](events)
	if len(told) != 2 {
		t.Fatalf("the group is told %d times, want 2: each to the other", len(told))
	}
	shared := fullStats.Only(state.PublicStats | state.StatLuck)
	for _, changed := range told {
		if changed.Stats != shared || changed.GroupID != 4 || len(changed.Members) != 1 ||
			changed.Members[0] == changed.CharacterID {
			t.Fatalf("a member is told %+v, want the shared stats to the other", changed)
		}
	}
}

func TestAGroupThatSharesItsSightKnowsTheSightAndOneThatDoesNotDoesNot(t *testing.T) {
	for _, sharing := range []bool{true, false} {
		zoneLayerState := newState()
		group := state.Group{ID: 4, ShareSight: sharing}
		for id := state.CharacterID(1); id <= 2; id++ {
			character := aCharacterOfGroup(t, id, group, state.CharacterProgress{MajorRealm: 1})
			at := state.Vec{X: 2000 + 100*int32(id), Y: 2000}
			zoneLayerState.AddCharacterEntity(character, at)
		}
		view := zoneLayerState.View(viewedByCharacter(1))
		if len(view.GroupMembers) != 1 ||
			(view.GroupMembers[0].Stats.SightUnits != 0) != sharing {
			t.Fatalf("sharing %v: the group knows %+v", sharing, view.GroupMembers)
		}
		if view.OwnStats != fullStats {
			t.Fatalf("the viewer knows %+v of itself, want all", view.OwnStats)
		}
		for _, entityView := range view.Entities {
			if entityView.Stats != fullStats.Only(state.PublicStats) {
				t.Fatalf("an entity says %+v, want the public stats only", entityView.Stats)
			}
		}
	}
}

func TestNewProgressIsToldToTheCharacterAndItsGroupAndALeaverIsForgotten(t *testing.T) {
	group := state.Group{ID: 4}
	zoneLayerState := newState()
	for id := state.CharacterID(1); id <= 2; id++ {
		character := aCharacterOfGroup(t, id, group, state.CharacterProgress{})
		zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2000 + 100*int32(id), Y: 2000})
	}
	zoneLayerState.TakeEvents()
	progress := state.CharacterProgress{
		SpiritualQi: 4_294_967_295, MajorRealm: 100, MinorRealm: 100,
		Experience: 5, Level: 100_000_000,
	}
	if !zoneLayerState.SetCharacterProgress(1, progress) {
		t.Fatal("the progress of a character that is there was not set")
	}
	if zoneLayerState.SetCharacterProgress(9, progress) {
		t.Fatal("the progress of a character that is not there was set")
	}
	events := takenEvents(zoneLayerState)
	own := eventsOf[event.CharacterOwnChanged](events)
	told := eventsOf[event.CharacterGroupChanged](events)
	if len(own) != 1 || own[0].Progress != progress {
		t.Fatalf("the character was told %+v", own)
	}
	if len(told) != 1 || told[0].Progress != progress || told[0].Members[0] != 2 {
		t.Fatalf("the group was told %+v", told)
	}
	zoneLayerState.RemoveCharacterEntityFromWorld(1)
	left := eventsOf[event.CharacterGroupLeft](takenEvents(zoneLayerState))
	if len(left) != 1 || left[0].CharacterID != 1 || left[0].Members[0] != 2 {
		t.Fatalf("the group was told %+v of the one that left", left)
	}
}

func TestAMortalPersonHasNoEnergyWhateverItsStatsHoldAndACultivatorKeepsIt(t *testing.T) {
	mortal := aCharacterOfGroup(t, 1, state.Group{}, state.CharacterProgress{})
	if got := mortal.FinalStats(0).MaxEnergy; got != 0 {
		t.Fatalf("a mortal has %d energy, want 0", got)
	}
	cultivator := aCharacterOfGroup(t, 2, state.Group{}, state.CharacterProgress{MajorRealm: 1})
	if got := cultivator.FinalStats(0).MaxEnergy; got != fullStats.MaxEnergy {
		t.Fatalf("a cultivator has %d energy, want %d", got, fullStats.MaxEnergy)
	}
}
