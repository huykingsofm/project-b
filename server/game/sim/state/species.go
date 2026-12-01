package state

// Species is what a character is: a person that a player plays, or a kind of monster. A number is
// never changed or reused, because checkpoints and the event log write it.
type Species uint8

const (
	// SpeciesPerson is a character that a person plays. It is 0, so a character that is made with
	// no species is one.
	SpeciesPerson Species = iota
	// SpeciesRabbit is the first monster.
	SpeciesRabbit
)

// CorpseKindOf is the kind of the corpse that a monster of the species leaves, and false for a
// species that leaves none.
func CorpseKindOf(s Species) (KindID, bool) {
	if s == SpeciesRabbit {
		return RabbitCorpseKindID, true
	}
	return 0, false
}

// IsMonster says whether the character is a monster and not a person.
func (s Species) IsMonster() bool { return s != SpeciesPerson }
