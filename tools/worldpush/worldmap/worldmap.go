// Package worldmap reads the world map of a world: the point of each zone on a plane of its own,
// with the name that its words are found by, and the links between the zones that the tunnels of
// the world make. The client draws it as a graph (plan/en/world-map.md); the server does not read
// it.
package worldmap

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/huykingsofm/project-b/server/game/worldfile"
)

// namePattern is what the name of a zone is: a lower-case word, with digits and `_` after its
// first letter.
var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Place is the point of a zone on the world map: the number of the zone, counted from 1, the name
// that its words are found by (`zone.<name>.name`), and where it is on the plane.
type Place struct {
	Zone int    `json:"zone"`
	Name string `json:"name"`
	X    int32  `json:"x"`
	Y    int32  `json:"y"`
}

// Link is a line of the world map between two zones that a tunnel joins, by their numbers.
type Link struct {
	A int `json:"a"`
	B int `json:"b"`
}

// File is what the file of the world map says: the size of its plane, in its own units, and the
// point of each zone on it.
type File struct {
	Width  int32   `json:"width"`
	Height int32   `json:"height"`
	Zones  []Place `json:"zones"`
}

// WorldMap is the world map of a world, read and checked, with the links that its tunnels make.
type WorldMap struct {
	Width  int32   `json:"width"`
	Height int32   `json:"height"`
	Zones  []Place `json:"zones"`
	Links  []Link  `json:"links"`
}

// Load reads the world map of the world and checks it: every zone of the world has a point, once;
// no point is of a zone that is not there; each name is a word and no two are alike; every point is
// on the plane. A link is made for each pair of zones that a tunnel joins, once, in the order of
// the tunnels. A world with no world map has none: nil, with no error.
func Load(world *worldfile.File) (*WorldMap, error) {
	if world.WorldMap == "" {
		return nil, nil
	}
	var file File
	if err := world.ReadJSON(world.WorldMap, "the file of the world map", &file); err != nil {
		return nil, err
	}
	if problems := check(file, len(world.Zones)); len(problems) > 0 {
		return nil, errors.New("the world map does not hold together: " +
			strings.Join(problems, "; "))
	}
	return &WorldMap{
		Width: file.Width, Height: file.Height, Zones: file.Zones, Links: linksOf(world.Tunnels),
	}, nil
}

// Names are the names of the zones of the world map, in its order.
func (worldMap *WorldMap) Names() []string {
	names := make([]string, 0, len(worldMap.Zones))
	for _, place := range worldMap.Zones {
		names = append(names, place.Name)
	}
	return names
}

// check is what is wrong with the file of a world of the number of zones.
func check(file File, zoneCount int) []string {
	var problems []string
	if file.Width <= 0 || file.Height <= 0 {
		problems = append(problems, fmt.Sprintf("the plane is %d by %d", file.Width, file.Height))
	}
	placed := map[int]bool{}
	named := map[string]bool{}
	for _, place := range file.Zones {
		if place.Zone < 1 || place.Zone > zoneCount {
			problems = append(problems, fmt.Sprintf("the zone %d is not in the world", place.Zone))
		} else if placed[place.Zone] {
			problems = append(problems, fmt.Sprintf("the zone %d has two points", place.Zone))
		}
		placed[place.Zone] = true
		if !namePattern.MatchString(place.Name) || named[place.Name] {
			problems = append(problems, fmt.Sprintf(
				"the name %q of the zone %d is no word or is twice", place.Name, place.Zone))
		}
		named[place.Name] = true
		if place.X < 0 || place.X > file.Width || place.Y < 0 || place.Y > file.Height {
			problems = append(problems,
				fmt.Sprintf("the point of the zone %d is off the plane", place.Zone))
		}
	}
	for zone := 1; zone <= zoneCount; zone++ {
		if !placed[zone] {
			problems = append(problems, fmt.Sprintf("the zone %d has no point", zone))
		}
	}
	return problems
}

// linksOf is a link for each pair of zones that the tunnels join, once, in the order of the
// tunnels; a tunnel between two exits of one zone makes none.
func linksOf(tunnels []worldfile.Tunnel) []Link {
	links := []Link{}
	seen := map[[2]int]bool{}
	for _, tunnel := range tunnels {
		a, b := min(tunnel.A.Zone, tunnel.B.Zone), max(tunnel.A.Zone, tunnel.B.Zone)
		if a == b || seen[[2]int{a, b}] {
			continue
		}
		seen[[2]int{a, b}] = true
		links = append(links, Link{A: a, B: b})
	}
	return links
}
