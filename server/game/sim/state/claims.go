package state

// The kinds of claim that a connection may hold on this game's things. A new kind is added at the
// end of the list, and a number is never changed or reused.
const (
	// PlayerClaimKind is the person who plays: its ID is a PlayerID. A connection holds one, and
	// what the player plays follows from the events of the game, not from a second claim.
	PlayerClaimKind uint16 = iota + 1
)
