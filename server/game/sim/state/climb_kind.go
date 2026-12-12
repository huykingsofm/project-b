package state

// ClimbKind is how the characters of a species go up the steps of their cultivation, by what the
// configuration says: a number of a register that only grows, and the zonelayer looks the kind up
// in a table (climbRulesByKind of the package action), so a new kind is a new entry.
type ClimbKind uint8

const (
	// ClimbAutomatic is to go up by itself as soon as the qi pays for a step, as a monster does. It
	// is 0, so a species that says nothing has it.
	ClimbAutomatic ClimbKind = iota
	// ClimbByBreakthrough is to go up only by a breakthrough that its player asks for, as a person
	// does.
	ClimbByBreakthrough
)
