package worldfile_test

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
)

// The formulas of the skills that the client works out as well: each formula of the server, run on
// random inputs and on the inputs at their edges, and written to a file that the tests of the
// client read (client/test/skillFormulaVectors.test.ts). A formula of the server that changes
// makes this test fail until the file is made again with `go test ./server/game/worldfile -run
// SkillFormulaVectors -update`, and the client test fails until its formula follows.

const (
	skillFormulaVectorsFile = "testdata/skill_formula_vectors.json"
	skillFormulaVectorCases = 200 // the random cases of each formula
	skillFormulaVectorSeed  = 20261206
)

// skillFormulaVector is one case of a formula: its name, its inputs by name and what it gives.
type skillFormulaVector struct {
	Formula string           `json:"formula"`
	Inputs  map[string]int64 `json:"inputs"`
	Gives   int64            `json:"gives"`
}

func TestTheSkillFormulaVectorsThatTheClientWorksOutAreTheFormulasOfTheServer(t *testing.T) {
	random := rand.New(rand.NewPCG(skillFormulaVectorSeed, skillFormulaVectorSeed+1))
	var out bytes.Buffer
	out.WriteString("[\n")
	first := true
	for _, name := range action.SkillFormulaNames() {
		inputs, _ := action.SkillFormulaInputs(name)
		for index := range skillFormulaVectorCases + 2 {
			given := map[string]int64{}
			for _, input := range inputs {
				switch index {
				case 0:
					given[input] = 0
				case 1:
					given[input] = 10_000
				default:
					given[input] = random.Int64N(10_000) - 500
				}
			}
			gives, err := action.WorkOutSkillFormula(name, given)
			if err != nil {
				t.Fatal(err)
			}
			line, err := json.Marshal(
				skillFormulaVector{Formula: name, Inputs: given, Gives: gives},
			)
			if err != nil {
				t.Fatal(err)
			}
			if !first {
				out.WriteString(",\n")
			}
			first = false
			out.Write(line)
		}
	}
	out.WriteString("\n]\n")

	if *updateVectors {
		if err := os.WriteFile(skillFormulaVectorsFile, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(skillFormulaVectorsFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, out.Bytes()) {
		t.Fatalf("the formulas of the server differ from %s: if a formula changed on purpose, run "+
			"`go test ./server/game/worldfile -run SkillFormulaVectors -update` "+
			"and make the client follow it", skillFormulaVectorsFile)
	}
}
