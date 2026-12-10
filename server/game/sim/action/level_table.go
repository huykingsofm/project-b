package action

import (
	"fmt"
	"math"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// levelTable is how a species goes up in level: the experience that takes a character from each
// level to the next, from level 0 (so the greatest level is how many there are), and the
// potential points that each level gives. A table with none is a species that has no experience.
type levelTable struct {
	ExperienceToGoUp []int `json:"experience_to_go_up"`
	PointsPerLevel   int   `json:"points_per_level"`
}

// rise takes the levels that the experience of the progress pays for: each takes the experience it
// costs off and gives the points of a level, until the experience is short or the level is the
// greatest.
func (table levelTable) rise(progress state.CharacterProgress) state.CharacterProgress {
	for int(progress.Level) < len(table.ExperienceToGoUp) {
		cost := table.ExperienceToGoUp[progress.Level]
		if progress.Experience < uint32(cost) {
			break
		}
		progress.Experience -= uint32(cost)
		progress.Level++
		progress.PotentialPoints += uint32(table.PointsPerLevel)
	}
	return progress
}

// check refuses a level that costs nothing or less, and points that are less than none.
func (table levelTable) check() error {
	for level, cost := range table.ExperienceToGoUp {
		if cost <= 0 {
			return fmt.Errorf("the level %d costs %d experience", level, cost)
		}
	}
	if table.PointsPerLevel < 0 {
		return fmt.Errorf("a level gives %d points", table.PointsPerLevel)
	}
	return nil
}

// addCapped adds to a number of the progress, holding it to what its 32 bits keep.
func addCapped(number uint32, amount uint32) uint32 {
	if uint64(number)+uint64(amount) > math.MaxUint32 {
		return math.MaxUint32
	}
	return number + amount
}
