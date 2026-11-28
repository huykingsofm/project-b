package state

import "slices"

// The kinds of tag. A new kind is added at the end of the list, and a number is never changed or
// reused.
const (
	// PlayerTag is the person who plays: its number is a PlayerID.
	PlayerTag TagKind = iota + 1
	// CharacterTag is a character: its number is a CharacterID.
	CharacterTag
	// ZoneTag is the zone that something is in: its number is the ID of the engine of the zone.
	ZoneTag
	// ZoneLayerTag is the zonelayer that something is in: its number is the ID of its engine.
	ZoneLayerTag
)

// TagKind says what a Tag names.
type TagKind uint8

// Tag is one thing that is true of a viewer: where it is, who it is, who plays it.
type Tag struct {
	Kind TagKind
	ID   uint64
}

// Tags is what is true of a viewer at a moment, one tag for each kind at most: it is what a state
// is given to decide what the viewer may see of it. A value of Tags is never changed: With and
// Without return another.
type Tags struct {
	list []Tag
}

// NewTags makes the tags of the list; when a kind is in it more than once, the last counts.
func NewTags(tags ...Tag) Tags {
	var t Tags
	for _, tag := range tags {
		t = t.With(tag)
	}
	return t
}

// Get returns the number of the tag of the kind, and false when there is none.
func (t Tags) Get(kind TagKind) (uint64, bool) {
	for _, tag := range t.list {
		if tag.Kind == kind {
			return tag.ID, true
		}
	}
	return 0, false
}

// With returns the tags with the tag, which takes the place of the one of its kind.
func (t Tags) With(tag Tag) Tags {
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

// Without returns the tags with no tag of the kind.
func (t Tags) Without(kind TagKind) Tags {
	return Tags{list: slices.DeleteFunc(slices.Clone(t.list), func(tag Tag) bool {
		return tag.Kind == kind
	})}
}

// All returns the tags, ordered by kind.
func (t Tags) All() []Tag { return slices.Clone(t.list) }
