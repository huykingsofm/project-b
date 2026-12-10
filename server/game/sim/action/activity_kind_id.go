package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// The kinds of activity: the register of what a character does that lasts. The numbers count up
// from 1 and 0 is none. A new kind takes the next number, at the end of the list, and a number is
// never changed or reused, because checkpoints, the event log and the clients write it.
const (
	// WalkActivityKindID is a character going through the points of a move.
	WalkActivityKindID state.ActivityKindID = iota + 1
	// DragonFlightChargeActivityKindID is a character that charges dragon flight.
	DragonFlightChargeActivityKindID
	// SeclusionActivityKindID is a character that absorbs spiritual qi, standing still.
	SeclusionActivityKindID
)
