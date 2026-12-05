package action

// The slots of the equipment of a person, by their number: sample content (R2). Everyone who sees
// the person is told what the weapon is, which is drawn; the others are told to the person alone.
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
