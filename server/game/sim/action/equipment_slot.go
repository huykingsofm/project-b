package action

// The slots of the equipment of a person, by their number: sample content (R2). The first
// publicEquipmentSlotCount of them change the look, and everyone who sees the person is told what
// they hold; the others are told to the person alone.
const (
	weaponEquipmentSlot = iota
	hatEquipmentSlot
	capeEquipmentSlot
	outfitEquipmentSlot
	necklaceEquipmentSlot
	bracersEquipmentSlot
	bootsEquipmentSlot
	beltEquipmentSlot
	equipmentSlotCount
)

// equipmentSlotNames are the names of the slots by their numbers, which their words are keyed by.
var equipmentSlotNames = [equipmentSlotCount]string{
	weaponEquipmentSlot: "weapon", hatEquipmentSlot: "hat", capeEquipmentSlot: "cape",
	outfitEquipmentSlot: "outfit", necklaceEquipmentSlot: "necklace",
	bracersEquipmentSlot: "bracers", bootsEquipmentSlot: "boots", beltEquipmentSlot: "belt",
}

// publicEquipmentSlotCount is how many of the first slots change the look: the weapon, the hat and
// the cape. The outfit changes none until it has art.
const publicEquipmentSlotCount = capeEquipmentSlot + 1
