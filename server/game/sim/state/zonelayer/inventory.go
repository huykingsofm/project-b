package zonelayer

import (
	"math"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// InventorySlot is a slot of the inventory of a character: a stack of items of one kind, with the
// ID of the stack, or nothing (a count of 0).
type InventorySlot struct {
	inventoryItemID state.InventoryItemID
	itemID          state.ItemID
	count           uint32
}

// InventoryItemID is the ID of the stack in the slot, 0 when the slot is empty.
func (slot InventorySlot) InventoryItemID() state.InventoryItemID { return slot.inventoryItemID }

// ItemID is the kind of the items in the slot, 0 when the slot is empty.
func (slot InventorySlot) ItemID() state.ItemID { return slot.itemID }

// Count is how many items the slot holds.
func (slot InventorySlot) Count() uint32 { return slot.count }

// IsEmpty reports whether the slot holds nothing.
func (slot InventorySlot) IsEmpty() bool { return slot.count == 0 }

// decodeInventorySlot reads what InventorySlot.encode wrote.
func decodeInventorySlot(reader *binary.Reader) InventorySlot {
	return InventorySlot{
		inventoryItemID: reader.Uint[state.InventoryItemID](),
		itemID:          reader.Uint[state.ItemID](),
		count:           reader.Uint[uint32](),
	}
}

// encode writes the slot.
func (slot InventorySlot) encode(writer *binary.Writer) {
	writer.Uvarint(uint64(slot.inventoryItemID))
	writer.Uvarint(uint64(slot.itemID))
	writer.Uvarint(uint64(slot.count))
}

// hash works the slot into a hash.
func (slot InventorySlot) hash(hasher *sim.Hasher) {
	hasher.U64(uint64(slot.inventoryItemID))
	hasher.U64(uint64(slot.itemID))
	hasher.U64(uint64(slot.count))
}

// Inventory is the slots of a character, of a number that it was made with, and the ID of the
// last stack that it named: the next stack is one above, and an ID is never given twice.
type Inventory struct {
	slots               []InventorySlot
	lastInventoryItemID state.InventoryItemID
}

// NewInventory makes an inventory of empty slots; with none it holds no list, as a decoded one.
func NewInventory(slotCount uint32) Inventory {
	if slotCount == 0 {
		return Inventory{}
	}
	return Inventory{slots: make([]InventorySlot, slotCount)}
}

// DecodeInventory reads what Inventory.Encode wrote. It returns an error of the bytes
// (binary.ErrShort), also for a number of slots that the bytes left cannot hold.
func DecodeInventory(reader *binary.Reader) (Inventory, error) {
	inventory := Inventory{lastInventoryItemID: reader.Uint[state.InventoryItemID]()}
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return Inventory{}, err
	}
	if count > uint64(reader.Left()) {
		return Inventory{}, binary.ErrShort
	}
	if count == 0 {
		return inventory, nil
	}
	inventory.slots = make([]InventorySlot, 0, count)
	for range count {
		inventory.slots = append(inventory.slots, decodeInventorySlot(reader))
	}
	return inventory, reader.Err()
}

// Clone returns an inventory that shares nothing with this one.
func (inventory Inventory) Clone() Inventory {
	inventory.slots = slices.Clone(inventory.slots)
	return inventory
}

// Encode writes the inventory.
func (inventory Inventory) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(inventory.lastInventoryItemID))
	writer.Uvarint(uint64(len(inventory.slots)))
	for _, slot := range inventory.slots {
		slot.encode(writer)
	}
}

// Hash works the inventory into a hash.
func (inventory Inventory) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(inventory.lastInventoryItemID))
	hasher.U64(uint64(len(inventory.slots)))
	for _, slot := range inventory.slots {
		slot.hash(hasher)
	}
}

// Slots returns the slots in order, the empty ones included, in a slice made for the caller.
func (inventory Inventory) Slots() []InventorySlot { return slices.Clone(inventory.slots) }

// Slot returns the slot at the index, and false for an index that is no slot.
func (inventory Inventory) Slot(index int) (InventorySlot, bool) {
	if index < 0 || index >= len(inventory.slots) {
		return InventorySlot{}, false
	}
	return inventory.slots[index], true
}

// SlotIndexOf returns the index of the slot that holds the stack, and false when none does.
func (inventory Inventory) SlotIndexOf(id state.InventoryItemID) (int, bool) {
	if id == 0 {
		return 0, false
	}
	for index, slot := range inventory.slots {
		if slot.inventoryItemID == id {
			return index, true
		}
	}
	return 0, false
}

// CountOf is how many items of the kind the inventory holds, in all its slots.
func (inventory Inventory) CountOf(itemID state.ItemID) uint32 {
	var total uint32
	for _, slot := range inventory.slots {
		if slot.itemID == itemID {
			total += slot.count
		}
	}
	return total
}

// RoomFor is how many items of the kind the inventory has room for, at most stackLimit in a slot:
// what the stacks of the kind lack, and stackLimit for each empty slot.
// It is held to the largest count, so a large limit does not overflow it.
func (inventory Inventory) RoomFor(itemID state.ItemID, stackLimit uint32) uint32 {
	var room uint64
	for _, slot := range inventory.slots {
		switch {
		case slot.IsEmpty():
			room += uint64(stackLimit)
		case slot.itemID == itemID && slot.count < stackLimit:
			room += uint64(stackLimit - slot.count)
		}
	}
	return uint32(min(room, math.MaxUint32))
}

// add puts count items of a kind in the slots, at most stackLimit in a slot: first in the stacks of
// the kind, then in the empty slots in order, each of which gets a new ID. It returns how many did
// not fit, and the indexes of the slots that changed appended to changed.
func (inventory *Inventory) add(
	itemID state.ItemID, count, stackLimit uint32, changed []int,
) (uint32, []int) {
	for index := range inventory.slots {
		slot := &inventory.slots[index]
		if count == 0 {
			break
		}
		if slot.itemID != itemID || slot.count == 0 || slot.count >= stackLimit {
			continue
		}
		added := min(count, stackLimit-slot.count)
		slot.count += added
		count -= added
		changed = append(changed, index)
	}
	for index := range inventory.slots {
		if count == 0 || stackLimit == 0 {
			break
		}
		if !inventory.slots[index].IsEmpty() {
			continue
		}
		added := min(count, stackLimit)
		inventory.slots[index] = InventorySlot{
			inventoryItemID: inventory.nextInventoryItemID(), itemID: itemID, count: added,
		}
		count -= added
		changed = append(changed, index)
	}
	return count, changed
}

// delete empties the slot that holds the stack and returns its index, and false when no slot holds
// it.
func (inventory *Inventory) delete(id state.InventoryItemID) (int, bool) {
	index, found := inventory.SlotIndexOf(id)
	if !found {
		return 0, false
	}
	inventory.slots[index] = InventorySlot{}
	return index, true
}

// split takes count items off the stack, fewer than it holds, to the empty slot at toIndex, as a
// stack with a new ID. It returns the index of the slot of the stack, and false when it splits
// nothing: no slot holds the stack, the count is 0 or not fewer than the stack, or the slot at
// toIndex is not an empty slot.
func (inventory *Inventory) split(
	id state.InventoryItemID, count uint32, toIndex int,
) (int, bool) {
	fromIndex, found := inventory.SlotIndexOf(id)
	to, isSlot := inventory.Slot(toIndex)
	if !found || !isSlot || !to.IsEmpty() || count == 0 ||
		count >= inventory.slots[fromIndex].count {
		return 0, false
	}
	inventory.slots[fromIndex].count -= count
	inventory.slots[toIndex] = InventorySlot{
		inventoryItemID: inventory.nextInventoryItemID(),
		itemID:          inventory.slots[fromIndex].itemID, count: count,
	}
	return fromIndex, true
}

// move puts the stack in the slot at toIndex, and whatever that slot held in the slot that the
// stack left: both keep their IDs. It returns the index of the slot that the stack left, and false
// when it moves nothing: no slot holds the stack, toIndex is no slot, or it is the slot of the
// stack.
func (inventory *Inventory) move(id state.InventoryItemID, toIndex int) (int, bool) {
	fromIndex, found := inventory.SlotIndexOf(id)
	if _, isSlot := inventory.Slot(toIndex); !found || !isSlot || fromIndex == toIndex {
		return 0, false
	}
	inventory.slots[fromIndex], inventory.slots[toIndex] =
		inventory.slots[toIndex], inventory.slots[fromIndex]
	return fromIndex, true
}

// firstEmptySlotIndex returns the index of the first empty slot, and false when none is empty.
func (inventory Inventory) firstEmptySlotIndex() (int, bool) {
	index := slices.IndexFunc(inventory.slots, InventorySlot.IsEmpty)
	return index, index >= 0
}

// nextInventoryItemID counts the ID of a new stack.
func (inventory *Inventory) nextInventoryItemID() state.InventoryItemID {
	inventory.lastInventoryItemID++
	return inventory.lastInventoryItemID
}
