package engine

import "github.com/huykingsofm/project-b/platform/sim"

// Emitter is where an engine gives what changed in its state in a tick, for the clients: the events
// of the tick, in the order they happened, and the ID of the engine and the tick they came from. It
// is called by the goroutine of the engine at the end of every tick, between the plan and the
// publish, with no events as well: the engine and the tick are what the clients have of an engine
// that has nothing to tell. It should not wait; an emitter that does makes the engine wait. What an
// event is made of belongs to the game, which interprets it.
type Emitter interface {
	Emit(from sim.StateID, tick uint64, events []sim.Event)
}

// EngineRetirementListener is what an emitter implements to be told when an engine retires, which
// is when it emits no more: whoever holds something for the engine lets it go. The engine tells it
// after its own registrations are gone.
type EngineRetirementListener interface {
	EngineRetired(engine sim.StateID)
}

// NopEmitter discards the events.
type NopEmitter struct{}

// Emit discards the events.
func (NopEmitter) Emit(sim.StateID, uint64, []sim.Event) {}
