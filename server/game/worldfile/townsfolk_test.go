package worldfile_test

import (
	"os"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
)

// loadWithTownsfolk loads the world of the tests with the townsfolk given, and with farm-pig as
// the only look of `townsfolk.looks`.
func loadWithTownsfolk(t *testing.T, townsfolk string) (*worldfile.File, error) {
	t.Helper()
	files := theFiles()
	files["townsfolk"] = townsfolk
	path := worldfiletest.Write(t, theFile, aZone, `[]`, files)
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const noLooks = `"townsfolk.looks":[]`
	if !strings.Contains(string(text), noLooks) {
		t.Fatalf("the world of the tests does not hold %s", noLooks)
	}
	withLooks := strings.Replace(string(text), noLooks, `"townsfolk.looks":["farm-pig"]`, 1)
	if err := os.WriteFile(path, []byte(withLooks), 0o600); err != nil {
		t.Fatal(err)
	}
	return worldfile.Load(path)
}

func TestEveryZonelayerOfTheZoneHasTheTownsfolkOfTheFileWithItsWayAndLook(t *testing.T) {
	file, err := loadWithTownsfolk(t, `[{"zone": 1, "name": "farm_pig", "look": "farm-pig",
		"way": [{"x": 64, "y": 96}, {"x": 160, "y": 96}], "facing": 4}]`)
	if err != nil {
		t.Fatal(err)
	}
	c := clusterOf(t, file)

	for _, layer := range c.AllOfType[*zonelayerstate.State]() {
		st := layer.State()
		var townsfolk []zonelayerstate.Character
		for _, characterID := range st.CharacterIDs() {
			if character, _ := st.CharacterByID(characterID); character.Species() ==
				state.SpeciesTownsfolk {
				townsfolk = append(townsfolk, character)
			}
		}
		if len(townsfolk) != 1 {
			t.Fatalf("a zonelayer has %d townsfolk, want 1", len(townsfolk))
		}
		way := townsfolk[0].Way()
		if townsfolk[0].Name() != "farm_pig" || townsfolk[0].LookID() != 1 ||
			len(way.Points) != 2 || way.Points[1] != (state.Vec{X: 160, Y: 96}) || way.Facing != 4 {
			t.Fatalf("the townsfolk is %s of the look %d on the way %+v, want farm_pig of the "+
				"look 1 from (64, 96) to (160, 96)", townsfolk[0].Name(), townsfolk[0].LookID(),
				way)
		}
	}
}

func TestATownsfolkThatIsWrongIsRefusedWithWhatIsWrong(t *testing.T) {
	cases := []struct{ name, townsfolk, says string }{
		{"a name with a capital", `[{"zone": 1, "name": "Pig", "look": "farm-pig",
			"way": [{"x": 64, "y": 96}]}]`, "not a word of small letters"},
		{"a look that is not there", `[{"zone": 1, "name": "pig", "look": "goat",
			"way": [{"x": 64, "y": 96}]}]`, "none of townsfolk.looks"},
		{"a facing that is none", `[{"zone": 1, "name": "pig", "look": "farm-pig",
			"way": [{"x": 64, "y": 96}], "facing": 16}]`, "which is no facing"},
		{"a way with no point", `[{"zone": 1, "name": "pig", "look": "farm-pig",
			"way": []}]`, "a way with no point"},
		{"a point out of the map", `[{"zone": 1, "name": "pig", "look": "farm-pig",
			"way": [{"x": 64, "y": 96}, {"x": 9000, "y": 96}]}]`, "the point 2 (9000, 96)"},
		{"a zone that is not there", `[{"zone": 3, "name": "pig", "look": "farm-pig",
			"way": [{"x": 64, "y": 96}]}]`, "a zone that is not there"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := loadWithTownsfolk(t, c.townsfolk)
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("error %v, want one that says %q", err, c.says)
			}
		})
	}
}
