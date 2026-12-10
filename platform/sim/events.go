package sim

// Events is the events of a tick, in the order they happened: what the clients of a state should be
// told. It is the second region of a state: it is not data, it is not cloned and it is not
// published. Every state shares this one container; each has its own type of event (E), so an event
// of one state cannot be put in the events of another.
type Events[E any] struct{ events []E }

// Add appends an event.
func (events *Events[E]) Add(event E) { events.events = append(events.events, event) }

// Len returns how many events there are.
func (events *Events[E]) Len() int { return len(events.events) }

// Take returns the events and leaves it empty.
func (events *Events[E]) Take() []E {
	out := events.events
	events.events = nil
	return out
}
