package hidden_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/server/game/sim/state/hidden/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// layerID is the zonelayer that the characters of the tests were hidden from, at hiddenAt.
var (
	layerID  = sim.NewStateID(state.ZoneLayerType, 4)
	hiddenAt = state.Vec{X: 200, Y: 160}
)

func TestAHiddenCharacterIsKeptOnceAndLetGoWithEvents(t *testing.T) {
	hiddenState := hidden.NewState(sim.NewStateID(state.WorldType, 1))
	hiddenState.HideCharacter(hiddenCharacter(t, 1, 31))
	hiddenState.HideCharacter(hiddenCharacter(t, 1, 31))

	if hiddenState.CharacterCount() != 1 {
		t.Fatalf("the state holds %d characters, want 1", hiddenState.CharacterCount())
	}
	shown, ok := hiddenState.ShowCharacter(1)
	if _, again := hiddenState.ShowCharacter(1); !ok || again || shown.From.ZoneLayerID != layerID {
		t.Fatalf("the character was let go %v, then again %v, from %v", ok, again, shown.From)
	}
	want := []sim.Event{
		event.CharacterHidden{CharacterID: 1, PlayerID: 31},
		event.CharacterShown{CharacterID: 1, PlayerID: 31},
	}
	if got := hiddenState.TakeEvents(); !reflect.DeepEqual(got, want) {
		t.Fatalf("the events are %v, want %v", got, want)
	}
}

func TestAHiddenCharacterIsRemovedOnceAndSaysSo(t *testing.T) {
	hiddenState := hidden.NewState(sim.NewStateID(state.WorldType, 1))
	hiddenState.HideCharacter(hiddenCharacter(t, 1, 31))
	hiddenState.TakeEvents()

	removed, again := hiddenState.RemoveCharacter(1), hiddenState.RemoveCharacter(1)

	if !removed || again || hiddenState.CharacterCount() != 0 {
		t.Fatalf("the character was removed %v, then again %v; %d are left",
			removed, again, hiddenState.CharacterCount())
	}
	want := []sim.Event{event.CharacterRemoved{CharacterID: 1, PlayerID: 31}}
	if got := hiddenState.TakeEvents(); !reflect.DeepEqual(got, want) {
		t.Fatalf("the events are %v, want %v", got, want)
	}
}

// R13: a copy shares nothing with the state, and what CharacterByID returns shares nothing either.
func TestAChangeAfterCloneDoesNotChangeTheCopy(t *testing.T) {
	hiddenState := hidden.NewState(sim.NewStateID(state.WorldType, 1)).WithTickMs(1000)
	hiddenState.HideCharacter(hiddenCharacter(t, 1, 31))
	copied := hiddenState.Clone().(*hidden.State)
	before := copied.Hash()

	read, _ := hiddenState.CharacterByID(1)
	read.Character.SetHealth(1)
	read.Character.Elapse(5000)
	if hiddenState.Hash() != before {
		t.Fatal("a change of what CharacterByID returned changed the state")
	}
	hiddenState.HideCharacter(hiddenCharacter(t, 2, 32))
	hiddenState.ShowCharacter(1)
	hiddenState.SyncClock(1_800_000_000_000)
	hiddenState.AdvanceTick()

	if copied.Hash() != before || copied.CharacterCount() != 1 {
		t.Fatal("a change of the state changed its copy")
	}
	if len(copied.TakeEvents()) != 0 {
		t.Fatal("a copy has the events of the state")
	}
}

func TestAStateComesBackAsItWasWrittenAndACutOneIsAnError(t *testing.T) {
	hiddenState := hidden.NewState(sim.NewStateID(state.WorldType, 1)).WithTickMs(1000)
	hiddenState.SyncClock(1_800_000_000_000)
	hiddenState.AdvanceTick()
	hiddenState.HideCharacter(hiddenCharacter(t, 1, 31))
	hiddenState.HideCharacter(hiddenCharacter(t, 2, 32))
	hiddenState.TakeEvents()

	var writer binary.Writer
	if err := hiddenState.Encode(&writer); err != nil {
		t.Fatal(err)
	}
	reader := binary.NewReader(writer.B)
	got, err := hidden.DecodeState(reader, 1, action.SkillDecoder{})
	if err != nil || reader.Left() != 0 || !reflect.DeepEqual(got, hiddenState) ||
		got.Hash() != hiddenState.Hash() {
		t.Fatalf("got %+v, error %v, %d left; want %+v", got, err, reader.Left(), hiddenState)
	}
	for cut := range len(writer.B) {
		if _, err := hidden.DecodeState(binary.NewReader(writer.B[:cut]), 1,
			action.SkillDecoder{}); err == nil {
			t.Fatalf("%d of %d bytes were read", cut, len(writer.B))
		}
	}
}

// hiddenCharacter is the character with the ID, of the player, hidden from layerID.
func hiddenCharacter(
	t *testing.T, id state.CharacterID, player state.PlayerID,
) hidden.HiddenCharacter {
	t.Helper()
	character, err := zonelayer.NewCharacter(id, "An", state.CharacterStats{MaxHealth: 100})
	if err != nil {
		t.Fatal(err)
	}
	character.SetPlayerID(player)
	character.SetSkills(state.Skills{action.NewNormalAttackSkill(64, 10_000, 16_000)})
	return hidden.HiddenCharacter{
		Character:                character,
		From:                     hidden.From{ZoneLayerID: layerID, Position: hiddenAt},
		HiddenAtUnixMilliseconds: 1_800_000_000_000,
	}
}
