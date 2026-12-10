package zone

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/stablemap"
)

// SpiritualQiGrant is the spiritual qi that the zone gives to one of its zonelayers, in units.
type SpiritualQiGrant struct {
	ZoneLayerID sim.StateID
	Amount      uint32
}

// SpiritualQiPool is the spiritual qi that a zone holds for all its zonelayers: it makes
// perSecond units a second up to capacity, and shares what it holds by the demands that the
// zonelayers reported. The units are those of the points of the stats. A pool that makes none is
// a zone with no qi. A value with a Clone (R13).
type SpiritualQiPool struct {
	perSecond uint32
	capacity  uint32
	held      uint32
	// demands is what each zonelayer asked for since the last share, in units, by its ID
	demands stablemap.Map[sim.StateID, uint64]
}

// NewSpiritualQiPool makes an empty pool that makes perSecond units a second and holds capacity at
// most.
func NewSpiritualQiPool(perSecond, capacity uint32) SpiritualQiPool {
	return SpiritualQiPool{perSecond: perSecond, capacity: capacity}
}

// DecodeSpiritualQiPool reads what Encode wrote.
func DecodeSpiritualQiPool(reader *binary.Reader) (SpiritualQiPool, error) {
	pool := SpiritualQiPool{
		perSecond: reader.Uint[uint32](), capacity: reader.Uint[uint32](),
		held: reader.Uint[uint32](),
	}
	length, err := count(reader)
	if err != nil {
		return SpiritualQiPool{}, err
	}
	for range length {
		id := reader.Uint[sim.StateID]()
		pool.demands.Set(id, reader.Uvarint())
	}
	return pool, reader.Err()
}

// PerSecond is the units that the pool makes in a second.
func (pool SpiritualQiPool) PerSecond() uint32 { return pool.perSecond }

// Held is the units that the pool holds now.
func (pool SpiritualQiPool) Held() uint32 { return pool.held }

// Make adds units to the pool, up to its capacity.
func (pool *SpiritualQiPool) Make(units uint64) {
	pool.held = uint32(min(uint64(pool.capacity), uint64(pool.held)+units))
}

// RecordDemand keeps what a zonelayer asks for, in units, in place of what it asked for before.
func (pool *SpiritualQiPool) RecordDemand(zoneLayerID sim.StateID, units uint64) {
	pool.demands.Set(zoneLayerID, units)
}

// Share gives each zonelayer that asked what it asked for when the pool holds all that was asked,
// and else its part of what the pool holds, by what it asked, rounded down. The pool is lowered
// by what is given, the demands are forgotten, and the grants come in the order of the IDs of the
// zonelayers; a zonelayer that is given nothing has none.
func (pool *SpiritualQiPool) Share() []SpiritualQiGrant {
	ids := slices.Clone(pool.demands.Keys())
	slices.Sort(ids)
	var total uint64
	for _, id := range ids {
		demand, _ := pool.demands.Get(id)
		total += demand
	}
	var grants []SpiritualQiGrant
	var given uint64
	for _, id := range ids {
		demand, _ := pool.demands.Get(id)
		amount := demand
		if total > uint64(pool.held) {
			amount = uint64(pool.held) * demand / total
		}
		if amount > 0 {
			grants = append(grants, SpiritualQiGrant{ZoneLayerID: id, Amount: uint32(amount)})
			given += amount
		}
	}
	pool.held -= uint32(given)
	pool.demands.Clear()
	return grants
}

// Clone returns a copy that shares nothing with the pool.
func (pool SpiritualQiPool) Clone() SpiritualQiPool {
	pool.demands = pool.demands.Clone()
	return pool
}

// Encode writes the pool.
func (pool SpiritualQiPool) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(pool.perSecond))
	writer.Uvarint(uint64(pool.capacity))
	writer.Uvarint(uint64(pool.held))
	writer.Uvarint(uint64(pool.demands.Len()))
	for id, demand := range pool.demands.All() {
		writer.Uvarint(uint64(id))
		writer.Uvarint(demand)
	}
}

// Hash works the pool into the hash of a state.
func (pool SpiritualQiPool) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(pool.perSecond))
	hasher.U64(uint64(pool.capacity))
	hasher.U64(uint64(pool.held))
	for id, demand := range pool.demands.All() {
		hasher.U64(uint64(id))
		hasher.U64(demand)
	}
}
