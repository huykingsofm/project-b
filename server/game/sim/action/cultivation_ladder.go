package action

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/stablemap"
)

// cultivationStep is one minor realm of a major realm: its name (a key of the text of the world),
// the spiritual qi that takes a character past it (none for the last step of a ladder), the qi that
// whoever kills a character at it is given, and the stats that reaching it adds, by the names of
// the configuration (`max_health`, `physical_attack`, ...). The stats of the first step of a major
// realm are not here: the major realm gives its own (cultivationMajorRealm.EntryStats).
type cultivationStep struct {
	Name         string      `json:"name"`
	QiToGoUp     int         `json:"qi_to_go_up"`
	QiWhenKilled int         `json:"qi_when_killed"`
	Stats        statAmounts `json:"stats"`
	// BreakthroughBaseBasisPoints is the chance of a breakthrough from the step before anything
	// adds to it, and BreakthroughCooldownMilliseconds how long its attempt, won or lost, keeps the
	// character from another; the last step of a ladder has none of them.
	BreakthroughBaseBasisPoints      int `json:"breakthrough_base_basis_points"`
	BreakthroughCooldownMilliseconds int `json:"breakthrough_cooldown_milliseconds"`
}

// cultivationMajorRealm is a major realm: its name, what reaching its first step adds, and its
// minor steps, at least one.
type cultivationMajorRealm struct {
	Name       string            `json:"name"`
	EntryStats statAmounts       `json:"entry_stats"`
	Steps      []cultivationStep `json:"steps"`
}

// cultivationLadder is the realms that the characters of one species climb, in order: each of its
// major realms, each of its minor steps. A ladder with none is one that its species does not
// have: its characters never go up and give no qi. The qi is in the units of the points.
type cultivationLadder []cultivationMajorRealm

// qiWhenKilledAt is the qi that whoever kills a character at the major and minor realm is given,
// 0 where the ladder has no such step.
func (ladder cultivationLadder) qiWhenKilledAt(majorRealm, minorRealm uint8) uint32 {
	if int(majorRealm) >= len(ladder) || int(minorRealm) >= len(ladder[majorRealm].Steps) {
		return 0
	}
	return uint32(ladder[majorRealm].Steps[minorRealm].QiWhenKilled)
}

// stepAt is the step at the major and minor realm, and false where the ladder has none.
func (ladder cultivationLadder) stepAt(majorRealm, minorRealm uint8) (cultivationStep, bool) {
	if int(majorRealm) >= len(ladder) || int(minorRealm) >= len(ladder[majorRealm].Steps) {
		return cultivationStep{}, false
	}
	return ladder[majorRealm].Steps[minorRealm], true
}

// advance moves the progress to the step after its own, with no qi taken, and returns it with the
// stats that the step adds. It reports false, and changes nothing, at the last step of the ladder.
func (ladder cultivationLadder) advance(
	progress state.CharacterProgress,
) (state.CharacterProgress, statAmounts, bool) {
	if int(progress.MajorRealm) >= len(ladder) ||
		int(progress.MinorRealm) >= len(ladder[progress.MajorRealm].Steps) {
		return progress, statAmounts{}, false
	}
	realm := ladder[progress.MajorRealm]
	switch {
	case int(progress.MinorRealm)+1 < len(realm.Steps):
		progress.MinorRealm++
		return progress, realm.Steps[progress.MinorRealm].Stats, true
	case int(progress.MajorRealm)+1 < len(ladder):
		progress.MajorRealm++
		progress.MinorRealm = 0
		return progress, ladder[progress.MajorRealm].EntryStats, true
	default:
		return progress, statAmounts{}, false
	}
}

// climb takes the steps that the qi of the progress pays for: each takes the qi it costs off and
// moves the progress to the next step, until the qi is short, or the step is the last. It returns
// the progress after them and the stats that the steps it reached add.
func (ladder cultivationLadder) climb(
	progress state.CharacterProgress,
) (state.CharacterProgress, state.CharacterStats) {
	var added state.CharacterStats
	for {
		step, found := ladder.stepAt(progress.MajorRealm, progress.MinorRealm)
		if !found || step.QiToGoUp <= 0 || progress.SpiritualQi < uint32(step.QiToGoUp) {
			return progress, added
		}
		next, gained, advanced := ladder.advance(progress)
		if !advanced {
			return progress, added
		}
		progress = next
		progress.SpiritualQi -= uint32(step.QiToGoUp)
		added = added.Plus(statsOfNames(gained))
	}
}

// check refuses a ladder with a major realm that has no step, a step that costs or gives less than
// nothing, or a stat that is none.
func (ladder cultivationLadder) check() error {
	for majorIndex, realm := range ladder {
		if len(realm.Steps) == 0 {
			return fmt.Errorf("the major realm %d has no step", majorIndex)
		}
		if err := checkStatNames(realm.EntryStats); err != nil {
			return fmt.Errorf("the major realm %d: %w", majorIndex, err)
		}
		for minorIndex, step := range realm.Steps {
			if step.QiToGoUp < 0 || step.QiWhenKilled < 0 {
				return fmt.Errorf("the step %d.%d has a negative qi", majorIndex, minorIndex)
			}
			if step.BreakthroughBaseBasisPoints < 0 ||
				step.BreakthroughBaseBasisPoints > basisPointsWhole ||
				step.BreakthroughCooldownMilliseconds < 0 {
				return fmt.Errorf("the step %d.%d has a breakthrough that is out of range",
					majorIndex, minorIndex)
			}
			if err := checkStatNames(step.Stats); err != nil {
				return fmt.Errorf("the step %d.%d: %w", majorIndex, minorIndex, err)
			}
		}
	}
	return nil
}

// statsOfNames is the stats that the amounts by name make, the names being those of the
// configuration; a name that is none is left out (checkStatNames refuses it before).
func statsOfNames(amounts statAmounts) state.CharacterStats {
	var stats state.CharacterStats
	for name, amount := range amounts.All() {
		stats = stats.PlusStat(statsByName[name], int32(amount))
	}
	return stats
}

// checkStatNames refuses a name that is no stat that can be given by number.
func checkStatNames(amounts statAmounts) error {
	for name := range amounts.All() {
		if _, isStat := statsByName[name]; !isStat {
			return fmt.Errorf("%q is no stat", name)
		}
	}
	return nil
}

// statAmounts is an amount for each stat, by the name of the stat, in the order that the
// configuration writes them.
type statAmounts struct {
	stablemap.Map[string, int]
}

// UnmarshalJSON reads an object of amounts, keeping the order of its names.
func (amounts *statAmounts) UnmarshalJSON(data []byte) error {
	amounts.Clear()
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		if err == nil && token == nil {
			return nil
		}
		if err == nil {
			err = fmt.Errorf("the amounts of stats are %v, want an object", token)
		}
		return err
	}
	for decoder.More() {
		name, err := decoder.Token()
		if err != nil {
			return err
		}
		var amount int
		if err := decoder.Decode(&amount); err != nil {
			return err
		}
		amounts.Set(name.(string), amount)
	}
	return nil
}
