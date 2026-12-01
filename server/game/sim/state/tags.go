package state

import "slices"

// The kinds of tag. A new kind is added at the end of the list, and a number is never changed or
// reused.
const (
	// PlayerTagKind is the person who plays: its ID is a PlayerID.
	PlayerTagKind TagKind = iota + 1
	// CharacterTagKind is a character: its ID is a CharacterID.
	CharacterTagKind
	// ZoneTagKind is the zone that something is in: its ID is the ID of the engine of the zone.
	ZoneTagKind
	// ZoneLayerTagKind is the zonelayer that something is in: its ID is the ID of its engine.
	ZoneLayerTagKind
	// CellTagKind is the cell of the grid of its zonelayer that a viewer's subscription is centred
	// on: its ID is a CellRef packed. It is not where the viewer is: it follows the viewer only
	// when the viewer is two cells from it, so a viewer on the border of a cell does not change
	// what it subscribes to at every step.
	CellTagKind
	// SightTagKind is how far a viewer sees, in units: its ID is the number.
	SightTagKind
)

// TagKind says what a Tag names.
type TagKind uint8

// Tag is one thing that is true of a viewer: where it is, who it is, who plays it.
type Tag struct {
	Kind TagKind
	ID   uint64
}

// Tags is what is true of a viewer at a moment, one tag for each kind at most: it is what a state
// is given to decide what the viewer may see of it. A value of Tags is never changed: WithTag and
// WithoutKind return another.
type Tags struct {
	list []Tag
}

// NewTags makes the tags of the list; when a kind is in it more than once, the last counts.
func NewTags(tags ...Tag) Tags {
	var t Tags
	for _, tag := range tags {
		t = t.WithTag(tag)
	}
	return t
}

// IDOfKind returns the ID of the tag of the kind, and false when there is none.
func (t Tags) IDOfKind(kind TagKind) (uint64, bool) {
	for _, tag := range t.list {
		if tag.Kind == kind {
			return tag.ID, true
		}
	}
	return 0, false
}

// WithTag returns the tags with the tag, which takes the place of the one of its kind.
func (t Tags) WithTag(tag Tag) Tags {
	list := make([]Tag, 0, len(t.list)+1)
	for _, old := range t.list {
		if old.Kind != tag.Kind {
			list = append(list, old)
		}
	}
	list = append(list, tag)
	slices.SortFunc(list, func(a, b Tag) int { return int(a.Kind) - int(b.Kind) })
	return Tags{list: list}
}

// WithoutKind returns the tags with no tag of the kind.
func (t Tags) WithoutKind(kind TagKind) Tags {
	return Tags{list: slices.DeleteFunc(slices.Clone(t.list), func(tag Tag) bool {
		return tag.Kind == kind
	})}
}

// All returns the tags, ordered by kind.
func (t Tags) All() []Tag { return slices.Clone(t.list) }
