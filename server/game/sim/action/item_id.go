package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// The kinds of item: the register of what an inventory or the ground can hold, sample content
// (R2). The numbers count up from 1 and 0 is no item. A new kind takes the next number, at the end
// of the list, and a number is never changed or reused, because checkpoints, the event log and the
// clients write it.
const (
	SwordItemID state.ItemID = iota + 1
	RobeItemID
	HatItemID
	CapeItemID
	NecklaceItemID
	BracersItemID
	BootsItemID
	BeltItemID
	// DragonFlightItemID teaches the active skill dragon flight.
	DragonFlightItemID
	// MagicFocusItemID teaches a passive skill that adds magic attack.
	MagicFocusItemID
	HealingPillItemID
	RabbitFurItemID
	// the breakthrough pills, one for each major realm that a breakthrough reaches
	QiRefiningPillItemID
	FoundationPillItemID
	GoldenCorePillItemID
	NascentSoulPillItemID
	SpiritTransformationPillItemID
)
