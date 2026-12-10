package state

const (
	// SpeciesPerson is a character that a person plays. It is 0, so a character that is made with
	// no species is one.
	SpeciesPerson Species = iota
	// SpeciesRabbit is the first monster.
	SpeciesRabbit
	// SpeciesPig is a monster that never fights and runs from whoever hits it, which takes
	// another form after it was hit a number of times.
	SpeciesPig
	// SpeciesDeer is a monster that goes after a person and butts it, and leaves a corpse.
	SpeciesDeer
)

// corpseKindsBySpecies is the kind of the corpse that a monster of each species leaves: a new
// species that leaves one is a new entry (R0).
var corpseKindsBySpecies = map[Species]KindID{
	SpeciesRabbit: RabbitCorpseKindID, SpeciesDeer: DeerCorpseKindID,
}

// CorpseKindOf is the kind of the corpse that a monster of the species leaves, and false for a
// species that leaves none.
func CorpseKindOf(species Species) (KindID, bool) {
	kind, leaves := corpseKindsBySpecies[species]
	return kind, leaves
}

// Species is what a character is: a person that a player plays, or a kind of monster. A number is
// never changed or reused, because checkpoints and the event log write it.
type Species uint8

// IsMonster says whether the character is a monster and not a person.
func (species Species) IsMonster() bool { return species != SpeciesPerson }
