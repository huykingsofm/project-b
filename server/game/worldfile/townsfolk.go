package worldfile

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// townsfolkFacings is how many ways a townsfolk that stands may face: 0 is east, and they go round
// clockwise.
const townsfolkFacings = 16

// townsfolkNamePattern is what the word of the role of a townsfolk is made of: its name, by which
// the text has its words (`townsfolk.<name>.name`).
var townsfolkNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Townsfolk is a person or an animal of a zone that no player plays and nobody fights: every
// zonelayer of the zone has it. Name is the word of its role, Look the name of its look in
// `townsfolk.looks` of the configuration, and Way its points in units: one point stands it there,
// facing Facing (0 to 15, east first, clockwise); more walk it to the last and back, again and
// again. How fast it walks and how long it waits are in the configuration.
type Townsfolk struct {
	// Zone is the number of the zone, counted from 1.
	Zone   int     `json:"zone"`
	Name   string  `json:"name"`
	Look   string  `json:"look"`
	Way    []Point `json:"way"`
	Facing int     `json:"facing"`
}

// checkTownsfolk says what of the townsfolk of the file is wrong: a name that is not a word of
// small letters, a look that is none of `townsfolk.looks`, a facing that is none, a way with no
// point, and a point outside the map of its zone or where a body of `townsfolk.radius` does not
// fit by the walls.
func (file *File) checkTownsfolk() []string {
	var problems []string
	looks := file.townsfolkLooks()
	radius, _ := file.number("townsfolk.radius")
	tiles := map[int]*tilemap.TileMap{}
	for k, townsfolk := range file.Townsfolk {
		which := fmt.Sprintf("the townsfolk %d (%s) of the zone %d", k+1, townsfolk.Name,
			townsfolk.Zone)
		if townsfolk.Zone < 1 || townsfolk.Zone > len(file.maps) {
			continue // Check says that the zone is not there
		}
		if !townsfolkNamePattern.MatchString(townsfolk.Name) {
			addf(&problems, "%s has a name that is not a word of small letters", which)
		}
		if !slices.Contains(looks, townsfolk.Look) {
			addf(&problems, "%s has the look %q, which is none of townsfolk.looks", which,
				townsfolk.Look)
		}
		if townsfolk.Facing < 0 || townsfolk.Facing >= townsfolkFacings {
			addf(&problems, "%s faces %d, which is no facing", which, townsfolk.Facing)
		}
		if len(townsfolk.Way) == 0 {
			addf(&problems, "%s has a way with no point", which)
		}
		zoneTiles, made := tiles[townsfolk.Zone]
		if !made {
			made, err := file.makeTileMap(townsfolk.Zone - 1)
			if err != nil {
				continue // checkMap says that the map cannot be made
			}
			zoneTiles, tiles[townsfolk.Zone] = made, made
		}
		for index, point := range townsfolk.Way {
			if !zoneTiles.FreeForBody(state.Vec{X: point.X, Y: point.Y}, int32(radius)) {
				addf(&problems, "%s has the point %d (%d, %d) outside the map or in a wall", which,
					index+1, point.X, point.Y)
			}
		}
	}
	return problems
}

// townsfolkLooks are the names of `townsfolk.looks` of the configuration, none when the file does
// not give them as a list of names (CheckConfig and the configuration refuse it).
func (file *File) townsfolkLooks() []string {
	var looks []string
	if err := json.Unmarshal(file.Config["townsfolk.looks"], &looks); err != nil {
		return nil
	}
	return looks
}

// townsfolkSpecs are the townsfolk of the zone with the number (counted from 0), as the zone holds
// them, each with the number of its look from 1.
func (file *File) townsfolkSpecs(zone int) []state.TownsfolkSpec {
	looks := file.townsfolkLooks()
	var specs []state.TownsfolkSpec
	for _, townsfolk := range file.Townsfolk {
		if townsfolk.Zone != zone+1 {
			continue
		}
		way := state.Way{Facing: state.Facing(townsfolk.Facing)}
		for _, point := range townsfolk.Way {
			way.Points = append(way.Points, state.Vec{X: point.X, Y: point.Y})
		}
		specs = append(specs, state.TownsfolkSpec{
			Name: townsfolk.Name, LookID: state.LookID(slices.Index(looks, townsfolk.Look) + 1),
			Way: way,
		})
	}
	return specs
}
