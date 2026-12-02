package sim_test

import (
	"maps"
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/config/configtest"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func setMaxDepth(text string) []sim.ConfigOverride {
	return []sim.ConfigOverride{{Name: sim.MaxDepth.Name(), Text: text}}
}

func TestANewStateHasTheConfigurationItWasMadeWith(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	snap := s.Snapshot()
	if sim.MaxDepth.Get(snap) != 4 {
		t.Fatalf("max depth %d", sim.MaxDepth.Get(snap))
	}
	if s.Type() != sim.CoordinatorStateType {
		t.Fatalf("the state is of the type %d", s.Type())
	}
}

func TestAChangeSetsAVariable(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	if err := s.ApplyConfigChange(setMaxDepth("7")); err != nil {
		t.Fatal(err)
	}
	if snap := s.Snapshot(); sim.MaxDepth.Get(snap) != 7 {
		t.Fatalf("after a set: max depth %d", sim.MaxDepth.Get(snap))
	}
}

func TestAChangeThatLeavesEveryVariableAsItWasMakesNoNewSnapshot(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	_ = s.ApplyConfigChange(setMaxDepth("7"))
	before := s.Snapshot()
	if err := s.ApplyConfigChange(setMaxDepth("7")); err != nil || s.Snapshot() != before {
		t.Errorf("the same value: a new snapshot was made (%v)", err)
	}
}

func TestANameThatNoVariableDeclaresIsKeptAndTakenAwayByAnEmptyText(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	before := s.Snapshot()
	if err := s.ApplyConfigChange(
		[]sim.ConfigOverride{{Name: "no.such.variable", Text: "1"}},
	); err != nil || s.Snapshot() == before {
		t.Fatalf("a name that is none was not kept (%v)", err)
	}
	if text, _ := s.Snapshot().(*config.Snapshot).Text("no.such.variable"); text != "1" {
		t.Fatalf("the text of the name is %q, want 1", text)
	}
	if err := s.ApplyConfigChange(
		[]sim.ConfigOverride{{Name: "no.such.variable", Text: ""}},
	); err != nil {
		t.Fatal(err)
	}
	if _, kept := s.Snapshot().(*config.Snapshot).Text("no.such.variable"); kept {
		t.Fatal("an empty text did not take the name away")
	}
}

func TestAValueThatIsWrongRefusesTheWholeChangeAndChangesNothing(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	_ = s.ApplyConfigChange(setMaxDepth("7"))
	hash := s.Hash()
	for _, text := range []string{`"seven"`, "99", "2.5", ""} {
		if err := s.ApplyConfigChange(setMaxDepth(text)); err == nil {
			t.Errorf("%q was taken", text)
		}
	}
	if s.Hash() != hash || sim.MaxDepth.Get(s.Snapshot()) != 7 {
		t.Fatal("a refused change changed the state")
	}
}

func TestACloneIsNotChangedByTheStateItCameFromAndTheOtherWayRound(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	_ = s.ApplyConfigChange(setMaxDepth("7"))
	clone := s.Clone().(*sim.CoordinatorState)
	_ = s.ApplyConfigChange(setMaxDepth("9"))
	if sim.MaxDepth.Get(clone.Snapshot()) != 7 {
		t.Fatal("the clone followed the state")
	}
	_ = clone.ApplyConfigChange(setMaxDepth("3"))
	if sim.MaxDepth.Get(s.Snapshot()) != 9 {
		t.Fatal("the state followed the clone")
	}
}

func TestAStateWrittenAndReadBackHasTheSameHashAndTheSameConfiguration(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	s.AdvanceTick()
	_ = s.ApplyConfigChange(setMaxDepth("7"))
	var w binary.Writer
	if err := s.Encode(&w); err != nil {
		t.Fatal(err)
	}
	got, err := sim.DecodeCoordinatorState(binary.NewReader(w.B), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Hash() != s.Hash() || got.Tick() != 1 || sim.MaxDepth.Get(got.Snapshot()) != 7 {
		t.Fatal("the state that was read back differs")
	}
	for n := range len(w.B) {
		if _, err := sim.DecodeCoordinatorState(binary.NewReader(w.B[:n]), 1); err == nil {
			t.Fatalf("a state cut to %d of %d bytes was read", n, len(w.B))
		}
	}
}

func wantedConfig(t *testing.T, overrides map[string]string) *config.Snapshot {
	t.Helper()
	document := configtest.Document()
	maps.Copy(document, overrides)
	snap, err := config.Build(document)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func TestACommandMakesTheChangeToTheWantedSnapshotAndSaysNothingWhenNothingChanges(t *testing.T) {
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	wanted := wantedConfig(t, map[string]string{sim.MaxDepth.Name(): "7"})
	cmd, changed := sim.NewUpdateConfigCommand(s.Snapshot(), wanted)
	if !changed || !reflect.DeepEqual(cmd.Set, setMaxDepth("7")) {
		t.Fatalf("command %+v, changed %v", cmd, changed)
	}
	_ = s.ApplyConfigChange(cmd.Set)
	if _, changed := sim.NewUpdateConfigCommand(s.Snapshot(), wanted); changed {
		t.Fatal("the same snapshot made a command")
	}
}

func TestTheCommandAndTheActionAreWrittenAndReadBackAndTheActionChangesTheState(t *testing.T) {
	codecs := sim.NewCodecs()
	cmd := sim.UpdateConfigCommand{Set: setMaxDepth("7")}
	var w binary.Writer
	if err := sim.EncodeCommand(&w, cmd); err != nil {
		t.Fatal(err)
	}
	got, err := codecs.DecodeCommand(binary.NewReader(w.B), 1)
	if err != nil || !reflect.DeepEqual(got, cmd) {
		t.Fatalf("command read back as %+v (%v)", got, err)
	}
	actions := cmd.Translate()
	w = binary.Writer{}
	if err := sim.EncodeAction(&w, actions[0]); err != nil {
		t.Fatal(err)
	}
	read, err := codecs.DecodeAction(binary.NewReader(w.B), 1)
	if err != nil || !reflect.DeepEqual(read, actions[0]) {
		t.Fatalf("action read back as %+v (%v)", read, err)
	}
	s := sim.NewCoordinatorState(configtest.Snapshot(t))
	actions[0].Apply(&sim.Context{}, s, &sim.ActionRegistry[*sim.CoordinatorState]{}, nil)
	if sim.MaxDepth.Get(s.Snapshot()) != 7 {
		t.Fatal("the action did not set the variable")
	}
}
