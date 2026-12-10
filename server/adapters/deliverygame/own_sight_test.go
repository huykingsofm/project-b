package deliverygame_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// A character enters with the public stats only, and its sight comes in the event that the
// zonelayer tells it of itself: until then it sees nothing.
func TestTheDirectoryLearnsHowFarACharacterSeesFromWhatItIsToldOfItself(t *testing.T) {
	directory := deliverygame.NewCharacterDirectory()
	at := state.Vec{X: 1000, Y: 1000}
	near := state.Rect{Min: state.Vec{X: 1300, Y: 1000}, Max: state.Vec{X: 1300, Y: 1000}}
	directory.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
		CharacterID: 1, EntityID: 1, ZoneID: testkit.Zone1, Pos: at,
		Stats: state.CharacterStats{Radius: 24},
	})
	if owners := directory.OwnersSeeing(testkit.Layer1, near); len(owners) != 0 {
		t.Fatalf("a character that sees nothing yet sees a point 300 units away: %v", owners)
	}
	directory.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterOwnChanged{
		CharacterID: 1, Stats: state.CharacterStats{Radius: 24, SightUnits: 500},
	})
	owners := directory.OwnersSeeing(testkit.Layer1, near)
	if len(owners) != 1 || owners[0] != state.SightOwnerOfCharacter(1) {
		t.Fatalf("the owners that see a point 300 units away are %v, want the character", owners)
	}
}

// A change of the sight of a character after it entered comes as the event of that one stat.
func TestTheDirectoryFollowsTheSightOfACharacterThatChangesIt(t *testing.T) {
	directory := deliverygame.NewCharacterDirectory()
	at := state.Vec{X: 1000, Y: 1000}
	near := state.Rect{Min: state.Vec{X: 1300, Y: 1000}, Max: state.Vec{X: 1300, Y: 1000}}
	directory.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
		CharacterID: 1, EntityID: 1, ZoneID: testkit.Zone1, Pos: at,
		Stats: state.CharacterStats{Radius: 24},
	})
	directory.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterStatChanged{
		CharacterID: 1, Stat: state.StatSightUnits, Before: 0, After: 500,
	})
	if owners := directory.OwnersSeeing(testkit.Layer1, near); len(owners) != 1 {
		t.Fatalf("the owners that see a point 300 units away are %v, want the character", owners)
	}
	directory.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterStatChanged{
		CharacterID: 1, Stat: state.StatLuck, Before: 0, After: 9,
	})
	if owners := directory.OwnersSeeing(testkit.Layer1, near); len(owners) != 1 {
		t.Fatalf("another stat changed the sight: %v", owners)
	}
	directory.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterStatChanged{
		CharacterID: 1, Stat: state.StatSightUnits, Before: 500, After: 100,
	})
	if owners := directory.OwnersSeeing(testkit.Layer1, near); len(owners) != 0 {
		t.Fatalf("a character that sees 100 units sees a point 300 units away: %v", owners)
	}
}
