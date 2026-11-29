package config_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
)

// The tests declare variables of their own, with names that begin with "test.", so they do not
// depend on what the packages of the game declare. The declarations are made before the first
// snapshot is built, as every variable must be.
var (
	testCount = config.NewVar[int]("test.count", config.Range(1, 10))
	testRatio = config.NewVar[float64]("test.ratio", config.Range(0.0, 1.0))
	testOn    = config.NewVar[bool]("test.on")
	testName  = config.NewVar[string]("test.name")
	testKeys  = config.NewVar[[]string]("test.keys")
	testOther = config.NewVar[int]("test.other", config.Min(0))
	testPlain = config.NewVar[string](
		"test.plain", config.Parse(func(text string) (string, error) { return text, nil }),
	)
	testRoot   = config.NewVar[int]("test.root", config.Fixed, config.Public)
	testShared = config.NewVar[int]("test.shared", config.Public)
)

// document is a whole configuration, as the test variables need it, with the values of the
// overrides on top.
func document(overrides map[string]string) map[string]string {
	doc := map[string]string{
		"test.count": "3", "test.ratio": "0.5", "test.on": "false", "test.name": `"x"`,
		"test.keys": "[]", "test.other": "1", "test.plain": "x", "test.root": "64",
		"test.shared": "5",
	}
	maps.Copy(doc, overrides)
	return doc
}

func TestVariablesOfAnyKindAreParsedFromTheTextOfAJSONValue(t *testing.T) {
	s, err := config.Build(document(map[string]string{
		"test.count": "7", "test.ratio": "0.25", "test.on": "true", "test.name": `"abc"`,
		"test.keys": `["a","b"]`,
	}))
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if testCount.Get(s) != 7 || testRatio.Get(s) != 0.25 || !testOn.Get(s) ||
		testName.Get(s) != "abc" || !slices.Equal(testKeys.Get(s), []string{"a", "b"}) {
		t.Fatalf(
			"values = %v %v %v %v %v",
			testCount.Get(s), testRatio.Get(s), testOn.Get(s), testName.Get(s), testKeys.Get(s),
		)
	}
}

func TestADocumentThatLeavesAVariableOutIsRefusedAndNamesIt(t *testing.T) {
	doc := document(nil)
	delete(doc, "test.count")
	delete(doc, "test.name")

	snap, err := config.Build(doc)

	if err == nil || snap != nil || !strings.Contains(err.Error(), "test.count") ||
		!strings.Contains(err.Error(), "test.name") {
		t.Fatalf("snapshot %v, error %v; want no snapshot and an error naming both", snap, err)
	}
}

func TestABadValueRefusesTheWholeDocumentAndNamesEachOne(t *testing.T) {
	for _, text := range []string{`"seven"`, "11", "3 4", "", "2.5"} {
		bad := map[string]string{"test.count": text, "test.other": "5"}
		snap, err := config.Build(document(bad))
		if err == nil || snap != nil || !strings.Contains(err.Error(), "test.count") {
			t.Errorf("value %q: snapshot %v, error %v; want no snapshot and an error naming "+
				"test.count", text, snap, err)
		}
	}

	_, err := config.Build(document(map[string]string{
		"test.count": "99", "test.name": "5", "test.other": "-1",
	}))
	if err == nil {
		t.Fatal("no error")
	}
	for _, name := range []string{"test.count", "test.name", "test.other"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not name %s", err, name)
		}
	}
}

func TestUnknownNamesAreIgnored(t *testing.T) {
	extra := map[string]string{"zeta": "1", "test.count": "4", "alpha": "2"}
	s, err := config.Build(document(extra))
	if err != nil {
		t.Fatal(err)
	}
	if testCount.Get(s) != 4 {
		t.Fatalf("count %d", testCount.Get(s))
	}
}

func TestAnOptionCanReplaceHowTheTextIsRead(t *testing.T) {
	s, err := config.Build(document(map[string]string{"test.plain": "plain text"}))
	if err != nil || testPlain.Get(s) != "plain text" {
		t.Fatalf("plain = %q, %v", testPlain.Get(s), err)
	}
}

func TestAFixedVariableIsSetByTheFirstDocumentAndNoDocumentAfterItChangesIt(t *testing.T) {
	first, err := config.Build(document(nil))
	if err != nil {
		t.Fatal(err)
	}
	if next, err := first.Apply(map[string]string{"test.count": "9"}); err != nil ||
		testCount.Get(next) != 9 {
		t.Fatalf("a variable that is not fixed was refused: %v", err)
	}
	if next, err := first.Apply(map[string]string{"test.root": "65"}); err == nil || next != nil ||
		!strings.Contains(err.Error(), "test.root") {
		t.Fatalf("a fixed variable was changed: snapshot %v, error %v", next, err)
	}
	if same, err := first.Apply(map[string]string{"test.root": "64"}); err != nil || same != first {
		t.Fatalf("the same value of a fixed variable was refused: %v", err)
	}
}

func TestThePublicVariablesAreTheOnesThatAreFlagged(t *testing.T) {
	s, err := config.Build(document(nil))
	if err != nil {
		t.Fatal(err)
	}

	got := s.PublicTexts()

	if len(got) < 2 || got["test.root"] != "64" || got["test.shared"] != "5" {
		t.Fatalf("public = %v, want test.root and test.shared", got)
	}
	if _, ok := got["test.count"]; ok {
		t.Fatal("a variable that is not public was told")
	}
}

func TestALateDeclarationAndANameDeclaredTwicePanic(t *testing.T) {
	mustPanic := func(what string, f func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", what)
			}
		}()
		f()
	}
	mustPanic("a name declared twice", func() { config.NewVar[int]("test.count") })
	config.Names() // the first snapshot
	mustPanic("a declaration after the first snapshot", func() { config.NewVar[int]("test.late") })
}

func TestGetOnANilSnapshotGivesTheZeroValue(t *testing.T) {
	if testCount.Get(nil) != 0 {
		t.Fatal("not the zero value")
	}
}
