package action

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// potentialGroupStat is a stat that a group raises, and by how much for each point spent on the
// group: in whole points for a stat that is counted in the units of the points
// (state.PointStats), else in the unit of the stat.
type potentialGroupStat struct {
	Stat     string `json:"stat"`
	PerPoint int    `json:"per_point"`
}

// potentialGroup is a group of stats that a player spends points on: its name (a key of the text
// of the world) and the stats that each point of it raises.
type potentialGroup struct {
	Name  string               `json:"name"`
	Stats []potentialGroupStat `json:"stats"`
}

// potentialGroups are the groups that a player spends its potential points on, in the order that
// they are shown. The list may be changed at any time (`potential.groups`, told to the clients).
type potentialGroups []potentialGroup

// potentialGroupsVar is the configuration of the groups.
var potentialGroupsVar = config.NewVar(
	"potential.groups", config.Public[potentialGroups], config.Check(potentialGroups.check),
)

// groupNamed is the group with the name, and false when there is none.
func (groups potentialGroups) groupNamed(name string) (potentialGroup, bool) {
	for _, group := range groups {
		if group.Name == name {
			return group, true
		}
	}
	return potentialGroup{}, false
}

// statsOfPoints is what the points spent on the group add to the stats of a character.
func (group potentialGroup) statsOfPoints(points uint32) state.CharacterStats {
	var added state.CharacterStats
	for _, groupStat := range group.Stats {
		stat := statsByName[groupStat.Stat]
		amount := int64(groupStat.PerPoint) * int64(points)
		if stat&state.PointStats != 0 {
			amount *= state.PointUnits
		}
		added = added.PlusStat(stat, int32(min(amount, maxStatValue)))
	}
	return added
}

// check refuses a group with no name, a name that two groups have, a stat that is none, and a
// number that is not positive.
func (groups potentialGroups) check() error {
	names := map[string]bool{}
	for index, group := range groups {
		if group.Name == "" || names[group.Name] {
			return fmt.Errorf("the group %d has no name, or a name that another has", index)
		}
		names[group.Name] = true
		for _, groupStat := range group.Stats {
			if _, isStat := statsByName[groupStat.Stat]; !isStat {
				return fmt.Errorf("the group %q: %q is no stat", group.Name, groupStat.Stat)
			}
			if groupStat.PerPoint <= 0 {
				return fmt.Errorf("the group %q raises %q by %d", group.Name, groupStat.Stat,
					groupStat.PerPoint)
			}
		}
	}
	return nil
}
