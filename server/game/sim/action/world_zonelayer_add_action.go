package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldZoneLayerAddAction asks the cluster for a zonelayer of a zone of the world, with room for
// Capacity characters, that heals them every RegenEvery ticks (0: never). The world lists the
// zonelayer when the cluster answers (worldstate.State.HandleDirective), and the zonelayer tells
// its zone that it is there when it starts (ZoneLayerAnnounceToZoneAction): the request only makes
// the engine (R12).
type WorldZoneLayerAddAction struct {
	ZoneID     sim.StateID
	Capacity   int32
	RegenEvery uint64 // in ticks of the zone
	TickMs     uint32 // how long a tick of the zone is, in milliseconds; the zonelayer ticks so too
	// Spawners are the places where monsters appear in the zonelayer: the world makes each from its
	// place and its configuration, registers the group of its monsters, and sends it to the
	// zonelayer
	Spawners state.SpawnerPlaces
}

// decodeWorldZoneLayerAddAction reads what Encode wrote.
func decodeWorldZoneLayerAddAction(
	r *binary.Reader, version codec.Version,
) (WorldZoneLayerAddAction, error) {
	a := WorldZoneLayerAddAction{
		ZoneID: r.Uint[sim.StateID](), Capacity: r.Int[int32](), RegenEvery: r.Uvarint(),
		TickMs: uint32(r.Uvarint()),
	}
	spawners, err := state.DecodeSpawnerPlaces(r, version)
	if err != nil {
		return WorldZoneLayerAddAction{}, err
	}
	a.Spawners = spawners
	return a, r.Err()
}

func (a WorldZoneLayerAddAction) ID() sim.ActionID { return WorldZoneLayerAddActionID }

func (a WorldZoneLayerAddAction) Priority() int16 { return PriorityResolve }

func (a WorldZoneLayerAddAction) Actor() any { return nil }

// Clone returns the action with a list of spawners of its own.
func (a WorldZoneLayerAddAction) Clone() sim.Action[*worldstate.State] {
	a.Spawners = a.Spawners.Clone()
	return a
}

// Apply asks for the zonelayer, which starts by telling its zone, and heals at its first tick and
// every RegenEvery ticks after (the action sets itself again).
func (a WorldZoneLayerAddAction) Apply(
	c *sim.Context, s *worldstate.State, r *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	start := []sim.Action[*zonelayerstate.State]{
		ZoneLayerAnnounceToZoneAction{Capacity: a.Capacity},
		ZoneLayerPopulateAction{},
	}
	if a.RegenEvery > 0 {
		start = append(start, ZoneLayerCharacterRegenAction{Every: a.RegenEvery})
	}
	for _, place := range a.Spawners {
		template, isMonster := characterTemplateOf(place.Species, r.Config(), a.TickMs)
		spec, hasLimits := monsterSpawnerSpecOf(place, r.Config(), a.TickMs)
		if isMonster && hasLimits {
			start = append(start, ZoneLayerSpawnerAddAction{
				Spec: spec, Template: template, Group: s.RegisterGroup(),
			})
		}
	}
	r.RequestCreateEngine(
		[]byte{worldstate.TagZoneLayer},
		zonelayerstate.NewState(a.ZoneID, c.Self).WithTickMs(a.TickMs), start...,
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a WorldZoneLayerAddAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.ZoneID))
	w.Varint(int64(a.Capacity))
	w.Uvarint(a.RegenEvery)
	w.Uvarint(uint64(a.TickMs))
	a.Spawners.Encode(w)
}
