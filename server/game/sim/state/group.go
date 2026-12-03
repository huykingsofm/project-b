package state

import (
	"cmp"
	"slices"

	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// GroupID names a group of characters: a party, a sect, an area. The world keeps the groups (R12)
// and a character is in one at most. 0 is no group.
type GroupID uint64

// Group is what the world keeps of a group, and what a character that joins it carries into a
// zonelayer. It is a value (R13).
type Group struct {
	ID GroupID
	// ShareSight says whether the characters of the group see what each of them sees: each shares
	// its own sight and no more, so what a character sees because of the group is not shared again.
	ShareSight bool
	// ShareStats is which stats of a character the other characters of the group know, beside the
	// ones that everyone knows (PublicStats). The sight is shared with the group that shares its
	// sight, whatever this says.
	ShareStats StatSet
}

// DecodeGroup reads what Encode wrote.
func DecodeGroup(reader *binary.Reader) (Group, error) {
	group := Group{
		ID:         GroupID(reader.Uvarint()),
		ShareSight: reader.Bool(),
		ShareStats: StatSet(reader.Uvarint()),
	}
	return group, reader.Err()
}

// Encode writes the group.
func (group Group) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(group.ID))
	writer.Bool(group.ShareSight)
	writer.Uvarint(uint64(group.ShareStats))
}

// IsSharing says whether the group is one whose characters share their sight: a character that is
// in no group, or in one that does not, sees by itself.
func (group Group) IsSharing() bool { return group.ID != 0 && group.ShareSight }

// SharedStats is the stats of a character that the other characters of its group know: the public
// ones, the ones that the group shares, and the sight when the group shares its sight. A character
// that is in no group shares none.
func (group Group) SharedStats() StatSet {
	shared := PublicStats | group.ShareStats
	if group.IsSharing() {
		shared |= StatSightUnits
	}
	return shared
}

// SightOwner is whose sight an entity is seen by: the group whose characters share their sight, or
// a character that sees by itself. One of the two is named and the other is 0.
type SightOwner struct {
	Group     GroupID
	Character CharacterID
}

// SightOwnerOfGroup is the sight that the characters of the group share.
func SightOwnerOfGroup(id GroupID) SightOwner { return SightOwner{Group: id} }

// SightOwnerOfCharacter is the sight of a character that sees by itself.
func SightOwnerOfCharacter(id CharacterID) SightOwner { return SightOwner{Character: id} }

// IsGroup says whether the owner is a group.
func (sightOwner SightOwner) IsGroup() bool { return sightOwner.Group != 0 }

// SightOwners is a list of owners of a sight.
type SightOwners []SightOwner

// Clone returns a list that shares nothing with this one.
func (sightOwners SightOwners) Clone() SightOwners { return slices.Clone(sightOwners) }

// Distinct puts the owners in order, the groups before the characters, each once. It changes the
// list that it is called on.
func (sightOwners SightOwners) Distinct() SightOwners {
	slices.SortFunc(sightOwners, func(sightOwner, b SightOwner) int {
		return cmp.Or(
			cmp.Compare(sightOwner.Group, b.Group), cmp.Compare(sightOwner.Character, b.Character),
		)
	})
	return slices.Compact(sightOwners)
}
