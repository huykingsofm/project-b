package state

import "fmt"

// Visibility says who is told of an entity: the ones whose sight reaches it, or everyone who
// watches the scope. A kind of entity declares it (Visible), a static entity by the type of its
// spec; the events of an entity say it in their audience, so the way that an event is sent never
// asks the kind.
type Visibility uint8

const (
	// VisibleInSight is for the ones whose sight reaches the entity. It is what an entity that
	// declares nothing is, and the zero value.
	VisibleInSight Visibility = iota
	// VisibleToAll is for everyone who watches the scope, however far they are: the entity is in
	// every view and what happens to it is told to every connection (a gate, a pillar of a sect,
	// a boss).
	VisibleToAll
)

// Visible is implemented by an entity that is seen by more than the ones in sight.
type Visible interface {
	Visibility() Visibility
}

// VisibilityOf is how the entity is seen.
func VisibilityOf(entity Entity) Visibility {
	if visible, ok := entity.(Visible); ok {
		return visible.Visibility()
	}
	return VisibleInSight
}

// VisibilityNames are the words that say a visibility in a configuration or a file: `sight` and
// `all`.
const (
	VisibilityNameInSight = "sight"
	VisibilityNameToAll   = "all"
)

// ParseVisibility reads the word of a visibility, and gives an error for a word that is neither.
func ParseVisibility(word string) (Visibility, error) {
	switch word {
	case VisibilityNameInSight:
		return VisibleInSight, nil
	case VisibilityNameToAll:
		return VisibleToAll, nil
	}
	return 0, fmt.Errorf(
		"the visibility %q is neither %q nor %q", word, VisibilityNameInSight, VisibilityNameToAll,
	)
}

// MoreVisible is the one of the two that more of the others see: an event that is about two
// entities is told to everyone as soon as one of them is seen by all.
func MoreVisible(visibility, b Visibility) Visibility { return max(visibility, b) }

// AudienceSeenBy is the audience of an event about something with the visibility, that covers the
// areas: everyone for what all see, and whoever sees a part of one of the areas for the rest.
func AudienceSeenBy(visibility Visibility, areas ...Rect) Audience {
	if visibility == VisibleToAll {
		return AudienceEveryone()
	}
	return AudienceInSightOf(areas...)
}
