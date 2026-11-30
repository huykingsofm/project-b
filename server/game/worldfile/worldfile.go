// Package worldfile reads the file that defines a world, and makes the world of it. The file is
// JSON and says everything that a new cluster starts from: the value of every variable of the
// configuration (the roots of the game that never change included), the zones with their maps and
// their zonelayers, and the exits that join them. Nothing of it is in the code as a default.
package worldfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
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
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// WorldID is the ID of the world engine of a cluster that Make makes: the first of its type.
var WorldID = sim.NewStateID(state.WorldType, 1)

const (
	// stepsToMake is how many ticks of the engines it takes the world to ask for the zones and the
	// zonelayers, and to take the answers; stepsToJoin is for the exits.
	stepsToMake = 4
	stepsToJoin = 3
)

// File is what the file says.
type File struct {
	// Config is the JSON value of every variable of the configuration, by name.
	Config map[string]json.RawMessage `json:"config"`
	// TickMs is how long a tick of the world is, in milliseconds.
	TickMs uint32 `json:"tickMs"`
	// Zones are numbered 1, 2, ... in this order; the zonelayers in the order of their zones.
	Zones []Zone `json:"zones"`
	// Exits join the zones, by their number in Zones, counted from 0.
	Exits []Exit `json:"exits"`
}

// Zone is a zone: its map, how long its tick is, and its zonelayers, which all have the tick of
// the zone and the same room and heal at the same period.
type Zone struct {
	Map Map `json:"map"`
	// TickMs is how long a tick of the zone and of each of its zonelayers is, in milliseconds. The
	// speed of a character in a second and the cooldown of an attack must be a whole number of
	// units and of ticks in it, or the file is refused.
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

// Map is the map of a zone: its size in cells, its spawn in units, and its walls.
type Map struct {
	WidthCells  int32 `json:"widthCells"`
	HeightCells int32 `json:"heightCells"`
	// Spawn is where characters appear, in units.
	Spawn Point `json:"spawn"`
	// WallRows has one string for each row of cells, from the top, one character for each cell:
	// WallRowCell is a wall and any other character is free. A row that is left out is free.
	WallRows []string `json:"wallRows"`
}

// Exit is an area of a zone, in cells (both ends included), that leads to a place, in units, of
// another zone.
type Exit struct {
	From    int   `json:"from"`
	To      int   `json:"to"`
	Min     Point `json:"min"`
	Max     Point `json:"max"`
	Arrival Point `json:"arrival"`
}

// WallRowCell is the character of a wall in a row of WallRows.
const WallRowCell = '#'

// Point is a place: in units for a spawn and an arrival, in cells for the ends of an exit.
type Point struct {
	X int32 `json:"x"`
	Y int32 `json:"y"`
}

// Load reads the file at the path. It returns an error when the file cannot be read, is not JSON,
// has a field that is not one of the fields above, or when the world it says does not hold together
// (see Check). The config is checked by CheckConfig.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("the world file: %w", err)
	}
	return Parse(data)
}

// Parse reads the file from its bytes, as Load does.
func Parse(data []byte) (*File, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var f File
	if err := decoder.Decode(&f); err != nil {
		return nil, fmt.Errorf("the world file is not well formed: %w", err)
	}
	if err := f.Check(); err != nil {
		return nil, err
	}
	return &f, nil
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

// Check returns an error that names what does not hold together in the world: a zone with no
// zonelayer, an exit that joins a zone that is not there.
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
				"the zone %d has no zonelayer or no room in one (layers, capacity)", i,
			))
		}
		problems = append(problems, f.checkTicks(i, zone)...)
	}
	for i, exit := range f.Exits {
		if exit.From < 0 || exit.From >= len(f.Zones) || exit.To < 0 || exit.To >= len(f.Zones) {
			problems = append(
				problems, fmt.Sprintf("the exit %d joins a zone that is not there", i),
			)
		}
	}
	if len(problems) > 0 {
		return errors.New("the world file does not hold together: " + strings.Join(problems, "; "))
	}
	return nil
}

// checkTicks says what of the times and the speed of the file does not come to whole ticks and
// whole units in the tick of the zone: a character that goes 190 units in a second cannot go a
// whole number of units in a tick of 30 ms, and the server will not round it.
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
	if speed, ok := f.number(speedName); ok && (speed*tick)%1000 != 0 {
		problems = append(problems, fmt.Sprintf(
			"a character goes %d units a second, which is not a whole number of units in a tick "+
				"of %d ms of the zone %d", speed, tick, number,
		))
	}
	if cooldown, ok := f.number(cooldownName); ok && cooldown%tick != 0 {
		problems = append(problems, fmt.Sprintf(
			"the cooldown of the attack is %d ms, which is not a whole number of the ticks of "+
				"%d ms of the zone %d", cooldown, tick, number,
		))
	}
	return problems
}

// The variables of the configuration that have to agree with the tick of a zone.
const (
	speedName    = "world.join.speed_per_second"
	cooldownName = "zonelayer.normal_attack.cooldown_ms"
)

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

// CheckConfig returns an error that names every variable of Config that no package declares and
// every declared variable that Config leaves out. It is asked once every package of the program is
// linked, since a package declares its variables as it starts.
func (f *File) CheckConfig() error {
	declared := config.Names()
	var problems []string
	for name := range f.Config {
		if !slices.Contains(declared, name) {
			problems = append(problems, "the variable "+name+" is not declared by the program")
		}
	}
	slices.Sort(problems)
	for _, name := range declared {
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

// Make makes the world of the file in the cluster: the world engine, the zones with their maps,
// the zonelayers, and the exits, by the commands of the game, and steps the cluster until they are
// made.
func (f *File) Make(c *cluster.Cluster) error {
	world, err := makeWorld(c, f.TickMs)
	if err != nil {
		return err
	}
	var commands []sim.Command[*worldstate.State]
	for i, zone := range f.Zones {
		tiles, err := zone.Map.make()
		if err != nil {
			return fmt.Errorf("the map of the zone %d: %w", i, err)
		}
		commands = append(commands, command.WorldZoneAddCommand{Tiles: tiles, TickMs: zone.TickMs})
	}
	for i, zone := range f.Zones {
		for range zone.Layers {
			commands = append(commands, command.WorldZoneLayerAddCommand{
				ZoneID: ZoneID(i), Capacity: zone.Capacity,
				RegenEvery: zone.RegenEveryMs / uint64(zone.TickMs), TickMs: zone.TickMs,
			})
		}
	}
	if err := send(world, commands); err != nil {
		return err
	}
	// the world asks, the cluster makes the engines, the world takes the answers, the zonelayers
	// tell their zones
	if err := stepping.Steps(c, stepsToMake); err != nil {
		return err
	}
	commands = commands[:0]
	for _, exit := range f.Exits {
		commands = append(commands, command.WorldZoneExitAddCommand{
			FromZoneID: ZoneID(exit.From), ToZoneID: ZoneID(exit.To),
			Area:    tilemap.AreaOf(cellOf(exit.Min), cellOf(exit.Max)),
			Arrival: state.Vec{X: exit.Arrival.X, Y: exit.Arrival.Y},
		})
	}
	if err := send(world, commands); err != nil {
		return err
	}
	return stepping.Steps(c, stepsToJoin)
}

func cellOf(p Point) tilemap.Cell { return tilemap.Cell{X: p.X, Y: p.Y} }

func (m Map) make() (*tilemap.TileMap, error) {
	cells, err := m.wallCells()
	if err != nil {
		return nil, err
	}
	return tilemap.New(m.WidthCells, m.HeightCells, state.Vec{X: m.Spawn.X, Y: m.Spawn.Y}, cells)
}

// wallCells is the cells that WallRows say are walls. The rows are no more than the height of the
// map, and each is as long as its width.
func (m Map) wallCells() ([]tilemap.Cell, error) {
	if int32(len(m.WallRows)) > m.HeightCells {
		return nil, fmt.Errorf(
			"%d rows of walls, the map is %d cells high", len(m.WallRows), m.HeightCells,
		)
	}
	var cells []tilemap.Cell
	for y, row := range m.WallRows {
		if int32(len(row)) != m.WidthCells {
			return nil, fmt.Errorf(
				"the row %d of walls has %d cells, want %d (the width in cells)",
				y, len(row), m.WidthCells,
			)
		}
		for x := range len(row) {
			if row[x] == WallRowCell {
				cells = append(cells, tilemap.Cell{X: int32(x), Y: int32(y)})
			}
		}
	}
	return cells, nil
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
