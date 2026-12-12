package state

// BubbleKind is what makes a character say a line that shows over its head: a number of a register
// that only grows, and 0 is none. The server keeps no text: each client writes the line from the
// kind and the variant that it was told.
type BubbleKind uint8

const (
	// BubbleIdle is a line said at random by a character that has stood idle for long.
	BubbleIdle BubbleKind = iota + 1
	BubbleAttack
	BubbleHurt
	BubbleKill
	BubbleLowHealth
	BubbleDeath
	BubbleRespawn
	BubbleLearnSkill
	BubbleBreakthroughSuccess
	BubbleBreakthroughFailure
	bubbleKindEnd
)

// IsKnown says whether the kind is one of the register.
func (kind BubbleKind) IsKnown() bool { return kind >= BubbleIdle && kind < bubbleKindEnd }
