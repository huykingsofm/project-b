// Package worldfile reads the files that define a world, and makes the world of them. The world
// file is JSON and says everything that a new cluster starts from: the value of every variable of
// the configuration (the roots of the game that never change included), the tick of the world, the
// zones with the map each is on and how long its tick is, and the tunnels that join the exits of
// the maps. It points, from its cwd, to the other files that it is made of: the file of the types
// of entity, the file of the art, and a file for each map. Nothing of it is in the code as a
// default.
package worldfile

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/cluster/stepping"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/text"
)

// WallRowCell is the character of a wall in a row of WallRows.
const WallRowCell = '#'

const (
	// stepsToMakeZones is how many ticks of the engines it takes the world to ask for the zones and
	// to take the answers; stepsToMakeLayers is the same for the zones and their zonelayers;
	// stepsToJoin is for the exits and the spawners.
	stepsToMakeZones  = 3
	stepsToMakeLayers = 4
	stepsToJoin       = 3
)

// WorldID is the ID of the world engine of a cluster that Make makes: the first of its type.
var WorldID = sim.NewStateID(state.WorldType, 1)

// speciesByName is the species that the world file names in a spawner.
var speciesByName = map[string]state.Species{
	"rabbit": state.SpeciesRabbit, "pig": state.SpeciesPig, "deer": state.SpeciesDeer,
}

// formNamesBySpecies is the names of the forms of each species that a spawner makes, by the number
// of the form, in the order of the forms of the species in the package action. A species with one
// form names it as the species.
var formNamesBySpecies = map[state.Species][]string{
	state.SpeciesRabbit: {"rabbit"},
	state.SpeciesPig:    {"piglet", "student"},
	state.SpeciesDeer:   {"deer"},
}

// spawnerRefillNamesBySpecies is, for a species, the variable of the configuration that says how
// many milliseconds pass between one monster that a spawner makes and the next.
var spawnerRefillNamesBySpecies = map[state.Species]string{
	state.SpeciesRabbit: "monster.rabbit.spawner.refill_every_milliseconds",
	state.SpeciesPig:    "monster.pig.spawner.refill_every_milliseconds",
	state.SpeciesDeer:   "monster.deer.spawner.refill_every_milliseconds",
}

// SpeciesNames are the names of the species that a world file may name, sorted.
func SpeciesNames() []string { return slices.Sorted(maps.Keys(speciesByName)) }

// FormNumber is the number that tells a form of a species, in the content and in the catalog of the
// art: the species and the form together.
func FormNumber(species state.Species, form state.FormID) uint32 {
	return uint32(species)<<8 | uint32(form)
}

// FormNames are the names of the forms of the species, by the number of the form: the name of the
// picture of a form and of its word in the language of the player. A species that no spawner makes
// has none.
func FormNames(species state.Species) []string { return formNamesBySpecies[species] }

// FormContentThings are the forms of the species that a world file may name, as things of the
// content, by the order of their numbers, which a client names in the language of its player. A
// form has no properties yet.
func FormContentThings() []text.ContentThing {
	var things []text.ContentThing
	for _, species := range speciesByName {
		for form, name := range formNamesBySpecies[species] {
			things = append(things, text.ContentThing{
				Kind: "form", Number: FormNumber(species, state.FormID(form)), Name: name,
			})
		}
	}
	slices.SortFunc(things, func(a, b text.ContentThing) int {
		return cmp.Compare(a.Number, b.Number)
	})
	return things
}

// SpeciesNumber is the number that the state and the protocol tell the species with the name by,
// and whether there is such a species.
func SpeciesNumber(name string) (state.Species, bool) {
	species, ok := speciesByName[name]
	return species, ok
}

// ZoneID is the ID of the zone with the number in Zones, counted from 0.
func ZoneID(number int) sim.StateID { return sim.NewStateID(state.ZoneType, uint64(number)+1) }

// Point is a place: in units for a spawn, an arrival and an origin, in cells for the ends of an
// exit.
type Point struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
}

// SpiritualQi is the spiritual qi that a zone makes and holds, in whole points.
type SpiritualQi struct {
	PerSecond uint32 `json:"perSecond"`
	Capacity  uint32 `json:"capacity"`
}

// Zone is a zone: the map it is on, how long its tick is, and its zonelayers, which all have the
// tick of the zone and the same room and heal at the same period.
type Zone struct {
	// Map is the path of the file of its map.
	Map string `json:"map"`
	// TickMs is how long a tick of the zone and of each of its zonelayers is, in milliseconds. The
	// speed of a character in a second must be a whole number of units in it, or the file is
	// refused.
	TickMs uint32 `json:"tickMs"`
	// Layers is how many zonelayers the zone has when it is made: copies of the zone that each
	// hold Capacity characters. A zone with no room in any of them gives a player that enters no
	// answer.
	Layers   int   `json:"layers"`
	Capacity int32 `json:"capacity"`
	// RegenEveryMs is how long it takes to heal the characters of a zonelayer, in milliseconds (0:
	// never); it must be a whole number of ticks of the zone.
	RegenEveryMs uint64 `json:"regenEveryMs"`
	// SpiritualQi is the qi that the zone makes: whole points of it a second, and the most it
	// holds, shared by all its zonelayers (0: none).
	SpiritualQi SpiritualQi `json:"spiritualQi"`
}

// TunnelEnd is an exit of the map of a zone.
type TunnelEnd struct {
	// Zone is the number of the zone, counted from 1.
	Zone int `json:"zone"`
	// Exit is the ID of the exit in the map of the zone.
	Exit string `json:"exit"`
}

// Tunnel joins two exits, one in each direction.
type Tunnel struct {
	A TunnelEnd `json:"a"`
	B TunnelEnd `json:"b"`
}

// Spawner is a place where monsters of a species appear: a circle of units round a center, in a
// zone. How many of them live at once, how often one that is missing appears and what a monster of
// the species is are in the configuration, since a file of places holds nothing else.
type Spawner struct {
	// Zone is the number of the zone, counted from 1.
	Zone    int    `json:"zone"`
	Species string `json:"species"`
	Center  Point  `json:"center"`
	Radius  int32  `json:"radius"`
}

// File is what the world file says, with the files that it points to once they are loaded.
type File struct {
	// Cwd is the directory that the paths of the files below are counted from, itself counted
	// from the directory of the world file unless it is absolute (the directory of the world file
	// when it is left out).
	Cwd string `json:"cwd"`
	// Config is the JSON value of every variable of the configuration, by name.
	Config map[string]json.RawMessage `json:"config"`
	// TickMs is how long a tick of the world is, in milliseconds.
	TickMs uint32 `json:"tickMs"`
	// Entities is the path of the file of the types of entity. The other files are the media
	// that tools/worldpush publishes for the clients, each left out for a world that has none:
	// Art the file of the art (the package worldart reads it), Audio the file of the songs and the
	// sounds (worldaudio), Text the file of the words of the content in each language (worldtext),
	// Fonts the file of the fonts (worldfont) and WorldMap the file of the place of each zone on
	// the world map (worldmap).
	Entities string `json:"entities"`
	Art      string `json:"art"`
	Audio    string `json:"audio"`
	Text     string `json:"text"`
	Fonts    string `json:"fonts"`
	WorldMap string `json:"worldMap"`
	// Zones are numbered 1, 2, ... in this order; the zonelayers in the order of their zones.
	Zones []Zone `json:"zones"`
	// Tunnels join the exits of the maps of the zones, by the number of the zone and the ID of
	// the exit.
	Tunnels []Tunnel `json:"tunnels"`
	// Spawners are the places where monsters appear, each in a zone: a map holds terrain, things
	// that stand on it, exits and the spawn point, and the places of the monsters are the world's.
	Spawners []Spawner `json:"spawners"`
	// Townsfolk are the people and the animals of the zones that no player plays.
	Townsfolk []Townsfolk `json:"townsfolk"`

	// what the paths above lead to, loaded by Load
	cwd      string
	entities EntitiesFile
	maps     []MapFile
}

// Load reads the world file at the path and the files that it points to. It returns an error when a
// file cannot be read, is not JSON, has a field that is not one of the fields of its kind, or when
// the world that they say does not hold together (see Check). The config is checked by
// CheckConfig.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("the world file: %w", err)
	}
	f, err := Parse(data)
	if err != nil {
		return nil, err
	}
	f.cwd = f.Cwd
	if !filepath.IsAbs(f.cwd) {
		f.cwd = filepath.Join(filepath.Dir(path), f.cwd)
	}
	if err := f.loadParts(); err != nil {
		return nil, err
	}
	if err := f.CheckParts(); err != nil {
		return nil, err
	}
	return f, nil
}

// Parse reads the world file from its bytes, without the files that it points to, as Load does.
func Parse(data []byte) (*File, error) {
	var f File
	if err := decodeStrict(data, &f, "the world file"); err != nil {
		return nil, err
	}
	if err := f.Check(); err != nil {
		return nil, err
	}
	return &f, nil
}

// ConfigDocument is the configuration of the file as the document that a config.Store takes: the
// text of the JSON value of each variable, by name.
func (file *File) ConfigDocument() map[string]string {
	document := make(map[string]string, len(file.Config))
	for name, value := range file.Config {
		document[name] = string(bytes.TrimSpace(value))
	}
	return document
}

// Directory is the directory that the paths of the files of the world are counted from.
func (file *File) Directory() string { return file.cwd }

// StaticTypes are the types of the static entities, as the file of the entities says them.
func (file *File) StaticTypes() []StaticType { return slices.Clone(file.entities.Static) }

// MapArt is the art of the map of the zone with the number, counted from 1, or nil when the map has
// none.
func (file *File) MapArt(zoneNumber int) *MapArt {
	if zoneNumber < 1 || zoneNumber > len(file.maps) {
		return nil
	}
	return file.maps[zoneNumber-1].Art
}

// PlacedTypes are the names of the types of the static entities that the map of the zone with the
// number, counted from 1, places, each once and sorted; none for a zone that is not there.
func (file *File) PlacedTypes(zoneNumber int) []string {
	if zoneNumber < 1 || zoneNumber > len(file.maps) {
		return nil
	}
	var names []string
	for _, placement := range file.maps[zoneNumber-1].Placements {
		names = append(names, placement.Type)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// ReadJSON reads the file at the path, counted from the cwd, into a value, and refuses a field that
// the value does not have; what names the file in an error.
func (file *File) ReadJSON(path, what string, into any) error {
	data, err := os.ReadFile(filepath.Join(file.cwd, path))
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return decodeStrict(data, into, what+" "+path)
}

// Check returns an error that names what does not hold together in the world file alone: a zone
// with no zonelayer, a tunnel to a zone that is not there, a time that is not whole ticks.
func (file *File) Check() error {
	var problems []string
	if len(file.Zones) == 0 {
		problems = append(problems, "the world has no zone")
	}
	if file.TickMs == 0 {
		problems = append(problems, "the world has no tick (tickMs)")
	}
	for i, zone := range file.Zones {
		if zone.Layers < 1 || zone.Capacity < 1 {
			problems = append(problems, fmt.Sprintf(
				"the zone %d has no zonelayer or no room in one (layers, capacity)", i+1,
			))
		}
		problems = append(problems, file.checkTicks(i+1, zone)...)
	}
	for i, tunnel := range file.Tunnels {
		for _, end := range []TunnelEnd{tunnel.A, tunnel.B} {
			if end.Zone < 1 || end.Zone > len(file.Zones) {
				problems = append(
					problems, fmt.Sprintf("the tunnel %d joins a zone that is not there", i),
				)
			}
		}
	}
	for i, spawner := range file.Spawners {
		if spawner.Zone < 1 || spawner.Zone > len(file.Zones) {
			problems = append(
				problems, fmt.Sprintf("the spawner %d is in a zone that is not there", i+1),
			)
		}
	}
	for i, townsfolk := range file.Townsfolk {
		if townsfolk.Zone < 1 || townsfolk.Zone > len(file.Zones) {
			problems = append(
				problems, fmt.Sprintf("the townsfolk %d is in a zone that is not there", i+1),
			)
		}
	}
	if len(problems) > 0 {
		return errors.New("the world file does not hold together: " + strings.Join(problems, "; "))
	}
	return nil
}

// CheckParts returns an error that names what does not hold together in the files that the world
// file points to: a type that two entities share, a placement of a type that is not there, a
// tunnel to an exit that is not in the map, a map that cannot be made. The art is checked by the
// package worldart.
func (file *File) CheckParts() error {
	problems := file.checkEntities()
	problems = append(problems, file.checkSpawners()...)
	problems = append(problems, file.checkTownsfolk()...)
	for i := range file.maps {
		problems = append(problems, file.checkMap(i)...)
	}
	for i, tunnel := range file.Tunnels {
		for _, end := range []TunnelEnd{tunnel.A, tunnel.B} {
			if end.Zone < 1 || end.Zone > len(file.maps) {
				continue
			}
			if file.maps[end.Zone-1].exit(end.Exit) == nil {
				problems = append(problems, fmt.Sprintf(
					"the tunnel %d ends at the exit %q, which the map of the zone %d has not",
					i, end.Exit, end.Zone,
				))
			}
		}
	}
	if len(problems) > 0 {
		return errors.New(
			"the files of the world do not hold together: " + strings.Join(problems, "; "),
		)
	}
	return nil
}

// CheckConfig returns an error that names every declared variable that Config leaves out. A name
// that no package declares is kept and read by config.Lazy, so it is not refused. It is asked once
// every package of the program is linked, since a package declares its variables as it starts.
func (file *File) CheckConfig() error {
	var problems []string
	for _, name := range config.Names() {
		if _, ok := file.Config[name]; !ok {
			problems = append(problems, "the variable "+name+" has no value")
		}
	}
	if len(problems) > 0 {
		return errors.New("the config of the world file: " + strings.Join(problems, "; "))
	}
	return nil
}

// Make makes the world of the files in the cluster: the world engine, its hidden engine, the zones
// with their maps and the static entities that stand on them, the zonelayers of each zone, and the
// spawners and the tunnels, by the commands of the game, and steps the cluster until they are made.
func (file *File) Make(c *cluster.Cluster) error {
	world, err := makeWorld(c, file.TickMs)
	if err != nil {
		return err
	}
	commands := []sim.Command[*worldstate.State]{command.WorldHiddenAddCommand{}}
	for i, zone := range file.Zones {
		tiles, err := file.makeTileMap(i)
		if err != nil {
			return fmt.Errorf("the map of the zone %d: %w", i+1, err)
		}
		statics, err := file.staticSpecs(i)
		if err != nil {
			return fmt.Errorf("the map of the zone %d: %w", i+1, err)
		}
		commands = append(commands, command.WorldZoneAddCommand{
			Tiles: tiles, Statics: statics, Townsfolk: file.townsfolkSpecs(i), TickMs: zone.TickMs,
			SpiritualQiPerSecond: zone.SpiritualQi.PerSecond * state.PointUnits,
			SpiritualQiCapacity:  zone.SpiritualQi.Capacity * state.PointUnits,
		})
	}
	if err := send(world, commands); err != nil {
		return err
	}
	// the world asks, the cluster makes the zones, the world takes the answers
	if err := stepping.Steps(c, stepsToMakeZones); err != nil {
		return err
	}
	if err := file.makeZoneLayers(c); err != nil {
		return err
	}
	commands = commands[:0]
	for _, spawner := range file.Spawners {
		commands = append(commands, command.WorldZoneSpawnerAddCommand{
			ZoneID: ZoneID(spawner.Zone - 1),
			Place: state.SpawnerPlace{
				Species: speciesByName[spawner.Species],
				Center:  state.Vec{X: spawner.Center.X, Y: spawner.Center.Y},
				Radius:  spawner.Radius,
			},
		})
	}
	for _, tunnel := range file.Tunnels {
		a, b := file.exitOf(tunnel.A), file.exitOf(tunnel.B)
		commands = append(commands,
			command.WorldZoneExitAddCommand{
				FromZoneID: ZoneID(tunnel.A.Zone - 1), ToZoneID: ZoneID(tunnel.B.Zone - 1),
				Area:    tilemap.AreaOf(cellOf(a.Min), cellOf(a.Max)),
				Arrival: state.Vec{X: b.Arrival.X, Y: b.Arrival.Y},
			},
			command.WorldZoneExitAddCommand{
				FromZoneID: ZoneID(tunnel.B.Zone - 1), ToZoneID: ZoneID(tunnel.A.Zone - 1),
				Area:    tilemap.AreaOf(cellOf(b.Min), cellOf(b.Max)),
				Arrival: state.Vec{X: a.Arrival.X, Y: a.Arrival.Y},
			},
		)
	}
	if err := send(world, commands); err != nil {
		return err
	}
	return stepping.Steps(c, stepsToJoin)
}

// loadParts reads the file of the entities and the file of each map; the file of the art is read by
// the package worldart.
func (file *File) loadParts() error {
	if file.Entities != "" {
		if err := file.ReadJSON(file.Entities, "the file of the entities",
			&file.entities); err != nil {
			return err
		}
	}
	file.maps = make([]MapFile, len(file.Zones))
	for i, zone := range file.Zones {
		what := fmt.Sprintf("the map of the zone %d", i+1)
		if err := file.ReadJSON(zone.Map, what, &file.maps[i]); err != nil {
			return err
		}
	}
	return nil
}

// checkTicks says what of the times of the file does not come to whole ticks in the tick of the
// zone. A speed is not checked: how far a character goes in a tick is rounded
// (state.RoundedPerTick).
func (file *File) checkTicks(number int, zone Zone) []string {
	if zone.TickMs == 0 {
		return []string{fmt.Sprintf("the zone %d has no tick (tickMs)", number)}
	}
	var problems []string
	tick := uint64(zone.TickMs)
	if zone.RegenEveryMs%tick != 0 {
		problems = append(problems, fmt.Sprintf(
			"the zone %d heals every %d ms, which is not a whole number of its ticks of %d ms",
			number, zone.RegenEveryMs, tick,
		))
	}
	return problems
}

// number is the value of a variable of the config that is a whole number, and whether the file
// gives one: a file that leaves a variable out is refused by CheckConfig, not here.
func (file *File) number(name string) (uint64, bool) {
	raw, ok := file.Config[name]
	if !ok {
		return 0, false
	}
	var n uint64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, false
	}
	return n, true
}

func (file *File) staticType(name string) *StaticType {
	for i := range file.entities.Static {
		if file.entities.Static[i].Name == name {
			return &file.entities.Static[i]
		}
	}
	return nil
}

func (file *File) checkEntities() []string {
	var problems []string
	ids, names := map[uint16]bool{}, map[string]bool{}
	for _, t := range file.entities.Static {
		if t.ID == 0 || ids[t.ID] || t.Name == "" || names[t.Name] {
			addf(&problems, "the type %q has an ID or a name that is used", t.Name)
		}
		ids[t.ID], names[t.Name] = true, true
		if err := t.Collision.check(); err != nil {
			addf(&problems, "the type %q: %v", t.Name, err)
		}
		if _, err := t.visibility(); err != nil {
			addf(&problems, "the type %q: %v", t.Name, err)
		}
	}
	return problems
}

func (file *File) checkMap(i int) []string {
	m, number := &file.maps[i], i+1
	var problems []string
	if _, err := file.makeTileMap(i); err != nil {
		addf(&problems, "the map of the zone %d: %v", number, err)
	}
	for _, p := range m.Placements {
		t := file.staticType(p.Type)
		if t == nil {
			addf(&problems, "the map of the zone %d puts %q, which is none", number, p.Type)
			continue
		}
		if _, err := t.staticSpec(state.Vec{X: p.Origin.X, Y: p.Origin.Y}, scaleOf(p)); err != nil {
			addf(&problems, "the map of the zone %d, a %q: %v", number, p.Type, err)
		}
	}
	return problems
}

// checkSpawners says what of the spawners of the file is wrong: a species that is none, a center
// outside the map of its zone, a radius below 0, a time of the configuration that is not a whole
// number of the ticks of the zone.
func (file *File) checkSpawners() []string {
	var problems []string
	for k, spawner := range file.Spawners {
		which := fmt.Sprintf("the spawner %d of the zone %d", k+1, spawner.Zone)
		if spawner.Zone < 1 || spawner.Zone > len(file.maps) {
			continue // Check says that the zone is not there
		}
		m, tick := &file.maps[spawner.Zone-1], uint64(file.Zones[spawner.Zone-1].TickMs)
		species, known := speciesByName[spawner.Species]
		switch {
		case !known:
			addf(&problems, "%s is of %q, which is no species", which, spawner.Species)
			continue
		case spawner.Radius < 0:
			addf(&problems, "%s has a radius below 0", which)
		}
		width, height := m.WidthCells*tilemap.CellSize, m.HeightCells*tilemap.CellSize
		if c := spawner.Center; c.X < 0 || c.Y < 0 || c.X >= width || c.Y >= height {
			addf(&problems, "%s is outside the map", which)
		}
		name := spawnerRefillNamesBySpecies[species]
		refill, ok := file.number(name)
		if ok && tick != 0 && refill%tick != 0 {
			addf(&problems, "%s makes a monster every %d ms (%s), which is not a whole number of "+
				"ticks of %d ms", which, refill, name, tick)
		}
	}
	return problems
}

// makeZoneLayers asks each zone for its zonelayers, by the commands of the game, and steps the
// cluster until they are made: the zone asks, the cluster makes the engines, the zone takes the
// answers.
func (file *File) makeZoneLayers(c *cluster.Cluster) error {
	for i, zoneFile := range file.Zones {
		zone, ok := c.FindOfType[*zonestate.State](ZoneID(i))
		if !ok {
			return fmt.Errorf("worldfile: the zone %d was not made", i+1)
		}
		for range zoneFile.Layers {
			regenEvery := zoneFile.RegenEveryMs / uint64(zoneFile.TickMs)
			made := command.ZoneZoneLayerCreateCommand{
				Capacity: zoneFile.Capacity, RegenEvery: regenEvery,
			}
			if !zone.SendCommand(made) {
				return fmt.Errorf("worldfile: the queue of the zone %d is full", i+1)
			}
		}
	}
	return stepping.Steps(c, stepsToMakeLayers)
}

// exitOf is the exit that the end of a tunnel is at: CheckParts has seen that it is there.
func (file *File) exitOf(end TunnelEnd) *MapExit { return file.maps[end.Zone-1].exit(end.Exit) }

// staticSpecs are the static entities that stand on the map of the zone with the number (counted
// from 0) when a zonelayer is made.
func (file *File) staticSpecs(zone int) ([]state.StaticSpec, error) {
	var specs []state.StaticSpec
	for _, p := range file.maps[zone].Placements {
		t := file.staticType(p.Type)
		if t == nil {
			return nil, fmt.Errorf("the type %q is none", p.Type)
		}
		spec, err := t.staticSpec(state.Vec{X: p.Origin.X, Y: p.Origin.Y}, scaleOf(p))
		if err != nil {
			return nil, fmt.Errorf("a %q: %w", p.Type, err)
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// makeTileMap is the walls, the terrain and the spawn of the map of the zone with the number
// (counted from 0).
func (file *File) makeTileMap(zone int) (*tilemap.TileMap, error) {
	m := file.maps[zone]
	cells, err := m.wallCells()
	if err != nil {
		return nil, err
	}
	terrain, err := m.terrain()
	if err != nil {
		return nil, err
	}
	return tilemap.New(
		m.WidthCells, m.HeightCells, state.Vec{X: m.Spawn.X, Y: m.Spawn.Y}, cells, terrain...,
	)
}

// decodeStrict reads JSON into a value and refuses a field that the value does not have.
func decodeStrict(data []byte, into any, what string) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("%s is not well formed: %w", what, err)
	}
	return nil
}

// scaleOf is the scale of a placement in thousandths, 1000 when it says none.
func scaleOf(placement Placement) int32 {
	if placement.Scale == 0 {
		return 1000
	}
	return int32(math.Round(placement.Scale * 1000))
}

func cellOf(point Point) tilemap.Cell { return tilemap.Cell{X: point.X, Y: point.Y} }

func send(
	world *engine.Engine[*worldstate.State], commands []sim.Command[*worldstate.State],
) error {
	for _, c := range commands {
		if !world.SendCommand(c) {
			return errors.New("worldfile: the queue of the world is full")
		}
	}
	return nil
}

func makeWorld(
	c *cluster.Cluster, tickMs uint32,
) (*engine.Engine[*worldstate.State], error) {
	made := sim.CreateEngineCommand{State: worldstate.NewState().WithTickMs(tickMs)}
	if !c.CoordinatorEngine().SendCommand(made) {
		return nil, errors.New("worldfile: the queue of the coordinator engine is full")
	}
	for range 10 { // the coordinator asks, the cluster makes the world, the world runs
		if err := stepping.Step(c); err != nil {
			return nil, err
		}
		if world, ok := c.FindOfType[*worldstate.State](WorldID); ok {
			return world, nil
		}
	}
	return nil, errors.New("worldfile: the world was not made in 10 ticks")
}

// addf adds a problem to the list.
func addf(problems *[]string, format string, args ...any) {
	*problems = append(*problems, fmt.Sprintf(format, args...))
}
