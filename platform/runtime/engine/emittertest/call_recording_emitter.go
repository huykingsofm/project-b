package emittertest

import (
	"sync"

	"github.com/huykingsofm/project-b/platform/sim"
)

// EmitCall is one call of an emitter: the engine and the tick it came from, and the events it held.
type EmitCall struct {
	From   sim.StateID
	Tick   uint64
	Events []sim.Event
}

// CallRecordingEmitter is an engine.Emitter that keeps every call it gets, for a test to look at.
type CallRecordingEmitter struct {
	mu      sync.Mutex
	calls   []EmitCall
	retired []sim.StateID
}

// Emit keeps the call.
func (r *CallRecordingEmitter) Emit(from sim.StateID, tick uint64, events []sim.Event) {
	r.mu.Lock()
	r.calls = append(r.calls, EmitCall{From: from, Tick: tick, Events: events})
	r.mu.Unlock()
}

// EngineRetired keeps the engine that retired.
func (r *CallRecordingEmitter) EngineRetired(engine sim.StateID) {
	r.mu.Lock()
	r.retired = append(r.retired, engine)
	r.mu.Unlock()
}

// Retired returns the engines that told it they retired, in the order they did.
func (r *CallRecordingEmitter) Retired() []sim.StateID {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]sim.StateID(nil), r.retired...)
}

// Calls returns the calls so far, in the order they were made.
func (r *CallRecordingEmitter) Calls() []EmitCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]EmitCall(nil), r.calls...)
}
