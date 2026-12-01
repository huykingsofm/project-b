package state

import (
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
}

// DecodeGroup reads what Encode wrote.
func DecodeGroup(r *binary.Reader) (Group, error) {
	g := Group{ID: GroupID(r.Uvarint()), ShareSight: r.Bool()}
	return g, r.Err()
}

// Encode writes the group.
func (g Group) Encode(w *binary.Writer) {
	w.Uvarint(uint64(g.ID))
	w.Bool(g.ShareSight)
}

// IsSharing says whether the group is one whose characters share their sight: a character that is
// in no group, or in one that does not, sees by itself.
func (g Group) IsSharing() bool { return g.ID != 0 && g.ShareSight }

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
func (o SightOwner) IsGroup() bool { return o.Group != 0 }
