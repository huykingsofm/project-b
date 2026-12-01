package state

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
func VisibilityOf(e Entity) Visibility {
	if v, ok := e.(Visible); ok {
		return v.Visibility()
	}
	return VisibleInSight
}

// MoreVisible is the one of the two that more of the others see: an event that is about two
// entities is told to everyone as soon as one of them is seen by all.
func MoreVisible(a, b Visibility) Visibility { return max(a, b) }

// AudienceSeenBy is the audience of an event about something with the visibility, that is at the
// points: everyone for what all see, and whoever sees one of the points for the rest.
func AudienceSeenBy(v Visibility, points ...Vec) Audience {
	if v == VisibleToAll {
		return AudienceEveryone()
	}
	return AudienceInSightOf(points...)
}
