package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldZoneAddAction asks the cluster for a zone of the world, on a map. The world lists the zone
// when the cluster answers (worldstate.State.HandleDirective), not here (R12): the request only
// makes the engine.
type WorldZoneAddAction struct {
	Tiles   *tilemap.TileMap
	Statics []state.StaticSpec
	TickMs  uint32 // how long a tick of the zone is, in milliseconds
}

// decodeWorldZoneAddAction reads what Encode wrote.
func decodeWorldZoneAddAction(
	r *binary.Reader, version codec.Version,
) (WorldZoneAddAction, error) {
	tiles, err := tilemap.Decode(r, version)
	if err != nil {
		return WorldZoneAddAction{}, err
	}
	statics, err := state.DecodeStaticSpecs(r, version)
	if err != nil {
		return WorldZoneAddAction{}, err
	}
	tickMs := uint32(r.Uvarint())
	return WorldZoneAddAction{Tiles: tiles, Statics: statics, TickMs: tickMs}, r.Err()
}

func (a WorldZoneAddAction) ID() sim.ActionID { return WorldZoneAddActionID }

func (a WorldZoneAddAction) Priority() int16 { return PriorityResolve }

func (a WorldZoneAddAction) Actor() any { return nil }

// Clone returns a copy that shares no map with the action.
func (a WorldZoneAddAction) Clone() sim.Action[*worldstate.State] {
	return WorldZoneAddAction{
		Tiles: a.Tiles.Clone(), Statics: state.CloneStaticSpecs(a.Statics), TickMs: a.TickMs,
	}
}

// Apply asks for the zone, which is of this world.
func (a WorldZoneAddAction) Apply(
	c *sim.Context, _ *worldstate.State, r *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	zone := zonestate.NewState(c.Self, a.Tiles).WithStatics(a.Statics).WithTickMs(a.TickMs)
	r.RequestCreateEngine([]byte{worldstate.TagZone}, zone)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a WorldZoneAddAction) Encode(w *binary.Writer) {
	a.Tiles.Encode(w)
	state.EncodeStaticSpecs(w, a.Statics)
	w.Uvarint(uint64(a.TickMs))
}
