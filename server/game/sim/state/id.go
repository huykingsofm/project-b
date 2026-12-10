// Package state holds what the states of the world, the zone, the zonelayer and the hidden engine
// of this game have in common: the IDs of what lives in them and the plain values that more than
// one of them uses. The state of each is in a package of its own below this one, and its events in
// a package of its own below that.
package state

import (
	"fmt"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// The types of the states of the game, which the codecs register. A number is never changed or
// reused, because checkpoints and the event log write it.
const (
	WorldType sim.StateType = iota + 1
	ZoneType
	ZoneLayerType
	HiddenType
)

func init() {
	sim.MapStateTypeToName(WorldType, "world")
	sim.MapStateTypeToName(ZoneType, "zone")
	sim.MapStateTypeToName(ZoneLayerType, "zonelayer")
	sim.MapStateTypeToName(HiddenType, "hidden")
}

// CharacterID names a character: a figure in the game. A character is not always played by a
// person. PlayerID names a player: the person who plays. A character may be linked to a player
// or not.
type (
	CharacterID uint64
	PlayerID    uint64
)

// EntityID names an entity that stands in a state: the body a character has in a zonelayer, an item
// on its ground, an exit of a zone. It is the number that the state counts for itself and never
// gives again, from 1, so an ID names one entity among those of its own state for good; it names
// none among those of another state. A command or an action that names an entity of another state
// holds the ID of that state beside it (0: the state it is run on). 0 is no entity.
type EntityID uint64

// EntityIDs is a list of entities, which is a value that can be cloned: an event holds one.
type EntityIDs []EntityID

// Clone returns a list that shares nothing with this one.
func (entityIDs EntityIDs) Clone() EntityIDs { return slices.Clone(entityIDs) }

// DecodeEntityID reads what Encode wrote.
func DecodeEntityID(reader *binary.Reader) (EntityID, error) {
	id := EntityID(reader.Uvarint())
	return id, reader.Err()
}

// String is the number, for a log.
func (entityID EntityID) String() string { return fmt.Sprintf("%d", uint64(entityID)) }

// Hash works the ID into a hash.
func (entityID EntityID) Hash(hasher *sim.Hasher) { hasher.U64(uint64(entityID)) }

// Encode writes the ID as a uvarint.
func (entityID EntityID) Encode(writer *binary.Writer) { writer.Uvarint(uint64(entityID)) }

// ItemID names a kind of item: what a dropped item is, and what an inventory holds.
type ItemID uint32

// InventoryItemID names a stack of items in the inventory of a character: the number that the
// character counts for itself and never gives again, from 1. A stack keeps it when it moves to
// another slot or grows, and a split makes a new one, so whatever points at an item of the
// inventory holds this ID and never the number of a slot, which changes. 0 is no stack.
type InventoryItemID uint64
