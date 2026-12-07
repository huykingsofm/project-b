package state

// AbsorbWhenKind is when the characters of a species absorb the spiritual qi of their zone, by what
// the configuration says: a number of a register that only grows, and the zonelayer looks the kind
// up in a table (absorptionRulesByKind of the package action), so a new kind is a new entry.
type AbsorbWhenKind uint8

const (
	// AbsorbNever is to absorb no qi. It is 0, so a species that says nothing has it.
	AbsorbNever AbsorbWhenKind = iota
	// AbsorbAlways is to absorb all the time, as a monster does.
	AbsorbAlways
	// AbsorbInSeclusion is to absorb while the character is in seclusion, as a person does.
	AbsorbInSeclusion
)
