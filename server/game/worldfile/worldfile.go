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
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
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
)

// WorldID is the ID of the world engine of a cluster that Make makes: the first of its type.
var WorldID = sim.NewStateID(state.WorldType, 1)

const (
	// stepsToMakeZones is how many ticks of the engines it takes the world to ask for the zones and
	// to take the answers; stepsToMakeLayers is the same for the zones and their zonelayers;
	// stepsToJoin is for the exits and the spawners.
	stepsToMakeZones  = 3
	stepsToMakeLayers = 4
	stepsToJoin       = 3
)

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
	// Entities is the path of the file of the types of entity, and Art the path of the file of the
	// art (left out for a world that has none).
	Entities string `json:"entities"`
	Art      string `json:"art"`
	// Zones are numbered 1, 2, ... in this order; the zonelayers in the order of their zones.
	Zones []Zone `json:"zones"`
	// Tunnels join the exits of the maps of the zones, by the number of the zone and the ID of
	// the exit.
	Tunnels []Tunnel `json:"tunnels"`
	// Spawners are the places where monsters appear, each in a zone: a map holds terrain, things
	// that stand on it, exits and the spawn point, and the places of the monsters are the world's.
	Spawners []Spawner `json:"spawners"`

	// what the paths above lead to, loaded by Load
	cwd      string
	entities EntitiesFile
	art      ArtFile
	manifest map[string]string
	maps     []MapFile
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

// Tunnel joins two exits, one in each direction.
type Tunnel struct {
	A TunnelEnd `json:"a"`
	B TunnelEnd `json:"b"`
}

// TunnelEnd is an exit of the map of a zone.
type TunnelEnd struct {
	// Zone is the number of the zone, counted from 1.
	Zone int `json:"zone"`
	// Exit is the ID of the exit in the map of the zone.
	Exit string `json:"exit"`
}

// WallRowCell is the character of a wall in a row of WallRows.
const WallRowCell = '#'

// Point is a place: in units for a spawn, an arrival and an origin, in cells for the ends of an
// exit.
type Point struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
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

// decodeStrict reads JSON into a value and refuses a field that the value does not have.
func decodeStrict(data []byte, into any, what string) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("%s is not well formed: %w", what, err)
	}
	return nil
}

// readJSON reads the file at the path, counted from the cwd, into a value.
func (f *File) readJSON(path, what string, into any) error {
	data, err := os.ReadFile(filepath.Join(f.cwd, path))
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return decodeStrict(data, into, what+" "+path)
}

// loadParts reads the file of the entities, the file of the art and the file of each map.
func (f *File) loadParts() error {
	if f.Entities != "" {
		if err := f.readJSON(f.Entities, "the file of the entities", &f.entities); err != nil {
			return err
		}
	}
	if f.Art != "" {
		if err := f.readJSON(f.Art, "the file of the art", &f.art); err != nil {
			return err
		}
		if f.art.BaseURL != "" && f.art.Manifest != "" {
			what := "the manifest of the art"
			if err := f.readJSON(f.art.Manifest, what, &f.manifest); err != nil {
				return err
			}
		}
	}
	f.maps = make([]MapFile, len(f.Zones))
	for i, zone := range f.Zones {
		what := fmt.Sprintf("the map of the zone %d", i+1)
		if err := f.readJSON(zone.Map, what, &f.maps[i]); err != nil {
			return err
		}
	}
	return nil
}

// ConfigDocument is the configuration of the file as the document that a config.Store takes: the
// text of the JSON value of each variable, by name.
func (f *File) ConfigDocument() map[string]string {
	document := make(map[string]string, len(f.Config))
	for name, value := range f.Config {
		document[name] = string(bytes.TrimSpace(value))
	}
	return document
}

// Check returns an error that names what does not hold together in the world file alone: a zone
// with no zonelayer, a tunnel to a zone that is not there, a time that is not whole ticks.
func (f *File) Check() error {
	var problems []string
	if len(f.Zones) == 0 {
		problems = append(problems, "the world has no zone")
	}
	if f.TickMs == 0 {
		problems = append(problems, "the world has no tick (tickMs)")
	}
	for i, zone := range f.Zones {
		if zone.Layers < 1 || zone.Capacity < 1 {
			problems = append(problems, fmt.Sprintf(
				"the zone %d has no zonelayer or no room in one (layers, capacity)", i+1,
			))
		}
		problems = append(problems, f.checkTicks(i+1, zone)...)
	}
	for i, tunnel := range f.Tunnels {
		for _, end := range []TunnelEnd{tunnel.A, tunnel.B} {
			if end.Zone < 1 || end.Zone > len(f.Zones) {
				problems = append(
					problems, fmt.Sprintf("the tunnel %d joins a zone that is not there", i),
				)
			}
		}
	}
	for i, spawner := range f.Spawners {
		if spawner.Zone < 1 || spawner.Zone > len(f.Zones) {
			problems = append(
				problems, fmt.Sprintf("the spawner %d is in a zone that is not there", i+1),
			)
		}
	}
	if len(problems) > 0 {
		return errors.New("the world file does not hold together: " + strings.Join(problems, "; "))
	}
	return nil
}

// checkTicks says what of the times of the file does not come to whole ticks in the tick of the
// zone. A speed is not checked: how far a character goes in a tick is rounded
// (state.RoundedPerTick).
func (f *File) checkTicks(number int, zone Zone) []string {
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
func (f *File) number(name string) (uint64, bool) {
	raw, ok := f.Config[name]
	if !ok {
		return 0, false
	}
	var n uint64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, false
	}
	return n, true
}

// CheckParts returns an error that names what does not hold together in the files that the world
// file points to: a type that two entities share, a placement of a type that is not there, a
// sprite or a tileset that is not in the art, a picture that is not a file, a tunnel to an exit
// that is not in the map, a map that cannot be made.
func (f *File) CheckParts() error {
	problems := f.checkEntities()
	problems = append(problems, f.checkArt()...)
	problems = append(problems, f.checkSpawners()...)
	for i := range f.maps {
		problems = append(problems, f.checkMap(i)...)
	}
	for i, tunnel := range f.Tunnels {
		for _, end := range []TunnelEnd{tunnel.A, tunnel.B} {
			if end.Zone < 1 || end.Zone > len(f.maps) {
				continue
			}
			if f.maps[end.Zone-1].exit(end.Exit) == nil {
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

func (f *File) staticType(name string) *StaticType {
	for i := range f.entities.Static {
		if f.entities.Static[i].Name == name {
			return &f.entities.Static[i]
		}
	}
	return nil
}

func (f *File) checkEntities() []string {
	var problems []string
	ids, names := map[uint16]bool{}, map[string]bool{}
	for _, t := range f.entities.Static {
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
		if t.Art != "" && f.sprite(t.Art) == nil {
			addf(&problems, "the type %q has the art %q, which is none", t.Name, t.Art)
		}
	}
	return problems
}

func (f *File) sprite(id string) *Sprite {
	for i := range f.art.Sprites {
		if f.art.Sprites[i].ID == id {
			return &f.art.Sprites[i]
		}
	}
	return nil
}

func (f *File) tileset(id string) *Tileset {
	for i := range f.art.Tilesets {
		if f.art.Tilesets[i].ID == id {
			return &f.art.Tilesets[i]
		}
	}
	return nil
}

func (f *File) checkArt() []string {
	var problems []string
	problems = append(problems, f.checkBaseURL()...)
	seen := map[string]bool{}
	check := func(id, image string) {
		if id == "" || seen[id] {
			addf(&problems, "the art %q has an ID that is used", id)
		}
		seen[id] = true
		if _, err := os.Stat(filepath.Join(f.cwd, image)); err != nil {
			addf(&problems, "the picture of the art %q: %v", id, err)
		}
		if problem := f.checkInManifest(image); problem != "" {
			addf(&problems, "the picture of the art %q: %s", id, problem)
		}
	}
	for _, t := range f.art.Tilesets {
		check(t.ID, t.Image)
		if t.TileSize < 1 || t.Columns < 1 || t.Padding < 0 {
			addf(
				&problems, "the tileset %q has a tile of %d units and a padding of %d",
				t.ID, t.TileSize, t.Padding,
			)
		}
	}
	for _, s := range f.art.Sprites {
		check(s.ID, s.Image)
	}
	problems = append(problems, f.checkUI()...)
	return problems
}

// checkBaseURL is what is wrong with the base URL of the art: it is not a URL with http or https
// and a host, or it has no manifest to go with it.
func (f *File) checkBaseURL() []string {
	if f.art.BaseURL == "" {
		return nil
	}
	var problems []string
	base, err := url.Parse(f.art.BaseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		addf(&problems, "the base URL of the art %q is not an http or https URL", f.art.BaseURL)
	}
	if f.art.Manifest == "" {
		problems = append(problems, "the art has a base URL and no manifest")
	}
	return problems
}

// checkInManifest says what is wrong when the art has a base URL and the manifest has no key for
// the picture at the path, and nothing otherwise.
func (f *File) checkInManifest(path string) string {
	if f.art.BaseURL == "" || f.art.Manifest == "" {
		return ""
	}
	if f.manifest[filepath.ToSlash(path)] == "" {
		return fmt.Sprintf("the manifest has no key for %q", path)
	}
	return ""
}

// checkUI is what is wrong with the pictures that the client draws by their ID.
func (f *File) checkUI() []string {
	var problems []string
	seen := map[string]bool{}
	for _, picture := range f.art.UI {
		if picture.ID == "" || seen[picture.ID] {
			addf(&problems, "the picture %q for the client has an ID that is used", picture.ID)
		}
		seen[picture.ID] = true
		if _, err := os.Stat(filepath.Join(f.cwd, picture.Image)); err != nil {
			addf(&problems, "the picture %q for the client: %v", picture.ID, err)
		}
		if problem := f.checkInManifest(picture.Image); problem != "" {
			addf(&problems, "the picture %q for the client: %s", picture.ID, problem)
		}
	}
	return problems
}

func (f *File) checkMap(i int) []string {
	m, number := &f.maps[i], i+1
	var problems []string
	if _, err := f.makeTileMap(i); err != nil {
		addf(&problems, "the map of the zone %d: %v", number, err)
	}
	for _, p := range m.Placements {
		t := f.staticType(p.Type)
		if t == nil {
			addf(&problems, "the map of the zone %d puts %q, which is none", number, p.Type)
			continue
		}
		if _, err := t.staticSpec(state.Vec{X: p.Origin.X, Y: p.Origin.Y}, scaleOf(p)); err != nil {
			addf(&problems, "the map of the zone %d, a %q: %v", number, p.Type, err)
		}
	}
	if m.Art != nil && m.Art.Minimap != "" {
		if _, err := os.Stat(filepath.Join(f.cwd, m.Art.Minimap)); err != nil {
			addf(&problems, "the minimap of the zone %d: %v", number, err)
		}
		if problem := f.checkInManifest(m.Art.Minimap); problem != "" {
			addf(&problems, "the minimap of the zone %d: %s", number, problem)
		}
	}
	if m.Art != nil {
		for _, layer := range m.Art.Layers {
			if f.tileset(layer.Tileset) == nil {
				problems = append(problems, fmt.Sprintf(
					"the layer %q of the map of the zone %d has the tileset %q, which is none",
					layer.Name, number, layer.Tileset,
				))
			}
		}
	}
	return problems
}

// scaleOf is the scale of a placement in thousandths, 1000 when it says none.
func scaleOf(p Placement) int32 {
	if p.Scale == 0 {
		return 1000
	}
	return int32(math.Round(p.Scale * 1000))
}

// CheckConfig returns an error that names every declared variable that Config leaves out. A name
// that no package declares is kept and read by config.Lazy, so it is not refused. It is asked once
// every package of the program is linked, since a package declares its variables as it starts.
func (f *File) CheckConfig() error {
	var problems []string
	for _, name := range config.Names() {
		if _, ok := f.Config[name]; !ok {
			problems = append(problems, "the variable "+name+" has no value")
		}
	}
	if len(problems) > 0 {
		return errors.New("the config of the world file: " + strings.Join(problems, "; "))
	}
	return nil
}

// ZoneID is the ID of the zone with the number in Zones, counted from 0.
func ZoneID(number int) sim.StateID { return sim.NewStateID(state.ZoneType, uint64(number)+1) }

// Make makes the world of the files in the cluster: the world engine, the zones with their maps and
// the static entities that stand on them, the zonelayers of each zone, and the spawners and the
// tunnels, by the commands of the game, and steps the cluster until they are made.
func (f *File) Make(c *cluster.Cluster) error {
	world, err := makeWorld(c, f.TickMs)
	if err != nil {
		return err
	}
	var commands []sim.Command[*worldstate.State]
	for i, zone := range f.Zones {
		tiles, err := f.makeTileMap(i)
		if err != nil {
			return fmt.Errorf("the map of the zone %d: %w", i+1, err)
		}
		statics, err := f.staticSpecs(i)
		if err != nil {
			return fmt.Errorf("the map of the zone %d: %w", i+1, err)
		}
		commands = append(commands, command.WorldZoneAddCommand{
			Tiles: tiles, Statics: statics, TickMs: zone.TickMs,
		})
	}
	if err := send(world, commands); err != nil {
		return err
	}
	// the world asks, the cluster makes the zones, the world takes the answers
	if err := stepping.Steps(c, stepsToMakeZones); err != nil {
		return err
	}
	if err := f.makeZoneLayers(c); err != nil {
		return err
	}
	commands = commands[:0]
	for _, spawner := range f.Spawners {
		commands = append(commands, command.WorldZoneSpawnerAddCommand{
			ZoneID: ZoneID(spawner.Zone - 1),
			Place: state.SpawnerPlace{
				Species: speciesByName[spawner.Species],
				Center:  state.Vec{X: spawner.Center.X, Y: spawner.Center.Y},
				Radius:  spawner.Radius,
			},
		})
	}
	for _, tunnel := range f.Tunnels {
		a, b := f.exitOf(tunnel.A), f.exitOf(tunnel.B)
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

// makeZoneLayers asks each zone for its zonelayers, by the commands of the game, and steps the
// cluster until they are made: the zone asks, the cluster makes the engines, the zone takes the
// answers.
func (f *File) makeZoneLayers(c *cluster.Cluster) error {
	for i, zoneFile := range f.Zones {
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
func (f *File) exitOf(end TunnelEnd) *MapExit { return f.maps[end.Zone-1].exit(end.Exit) }

func cellOf(p Point) tilemap.Cell { return tilemap.Cell{X: p.X, Y: p.Y} }

// staticSpecs are the static entities that stand on the map of the zone with the number (counted
// from 0) when a zonelayer is made.
func (f *File) staticSpecs(zone int) ([]state.StaticSpec, error) {
	var specs []state.StaticSpec
	for _, p := range f.maps[zone].Placements {
		t := f.staticType(p.Type)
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
func (f *File) makeTileMap(zone int) (*tilemap.TileMap, error) {
	m := f.maps[zone]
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

// speciesByName is the species that the world file names in a spawner.
var speciesByName = map[string]state.Species{"rabbit": state.SpeciesRabbit}

// spawnerRefillNamesBySpecies is, for a species, the variable of the configuration that says how
// many milliseconds pass between one monster that a spawner makes and the next.
var spawnerRefillNamesBySpecies = map[state.Species]string{
	state.SpeciesRabbit: "monster.rabbit.spawner.refill_every_milliseconds",
}

// checkSpawners says what of the spawners of the file is wrong: a species that is none, a center
// outside the map of its zone, a radius below 0, a time of the configuration that is not a whole
// number of the ticks of the zone.
func (f *File) checkSpawners() []string {
	var problems []string
	for k, spawner := range f.Spawners {
		which := fmt.Sprintf("the spawner %d of the zone %d", k+1, spawner.Zone)
		if spawner.Zone < 1 || spawner.Zone > len(f.maps) {
			continue // Check says that the zone is not there
		}
		m, tick := &f.maps[spawner.Zone-1], uint64(f.Zones[spawner.Zone-1].TickMs)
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
		refill, ok := f.number(name)
		if ok && tick != 0 && refill%tick != 0 {
			addf(&problems, "%s makes a monster every %d ms (%s), which is not a whole number of "+
				"ticks of %d ms", which, refill, name, tick)
		}
	}
	return problems
}

// ClientDocument is the document that the clients are given.
func (f *File) ClientDocument() ([]byte, error) {
	doc := ClientDocument{
		Art: map[string]clientArt{}, Types: map[string]clientType{}, Zones: map[string]clientZone{},
		UI: map[string]string{},
	}
	for _, picture := range f.art.UI {
		doc.UI[picture.ID] = f.assetURL(picture.Image)
	}
	for _, t := range f.art.Tilesets {
		doc.Art[t.ID] = clientArt{
			Kind: "tileset", Image: f.assetURL(t.Image), TileSize: t.TileSize, Columns: t.Columns,
			Padding: t.Padding,
		}
	}
	for _, s := range f.art.Sprites {
		doc.Art[s.ID] = clientArt{
			Kind: "sprite", Image: f.assetURL(s.Image), AnchorX: s.AnchorX, AnchorY: s.AnchorY,
		}
	}
	for _, t := range f.entities.Static {
		footX, footY := t.footPoint()
		doc.Types[strconv.Itoa(int(t.ID))] = clientType{
			Name: t.Name, Sprite: t.Art, Ground: t.Ground, FootX: footX, FootY: footY,
		}
	}
	for i, m := range f.maps {
		zone := clientZone{}
		if m.Art != nil {
			zone.Layers = m.Art.Layers
			if m.Art.Minimap != "" {
				zone.Minimap = f.assetURL(m.Art.Minimap)
			}
		}
		doc.Zones[strconv.Itoa(i+1)] = zone
	}
	return json.Marshal(doc)
}

// Asset is the file of the picture that a URL path (under AssetsURL) asks for, and whether the
// art has such a picture: nothing else of the cwd is given.
func (f *File) Asset(urlPath string) (string, bool) {
	for _, t := range f.art.Tilesets {
		if f.assetURL(t.Image) == urlPath {
			return filepath.Join(f.cwd, t.Image), true
		}
	}
	for _, s := range f.art.Sprites {
		if f.assetURL(s.Image) == urlPath {
			return filepath.Join(f.cwd, s.Image), true
		}
	}
	for _, picture := range f.art.UI {
		if f.assetURL(picture.Image) == urlPath {
			return filepath.Join(f.cwd, picture.Image), true
		}
	}
	for _, m := range f.maps {
		if m.Art != nil && m.Art.Minimap != "" && f.assetURL(m.Art.Minimap) == urlPath {
			return filepath.Join(f.cwd, m.Art.Minimap), true
		}
	}
	return "", false
}
