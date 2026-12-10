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
func (callRecordingEmitter *CallRecordingEmitter) Emit(from sim.StateID, tick uint64,
	events []sim.Event) {
	callRecordingEmitter.mu.Lock()
	callRecordingEmitter.calls = append(callRecordingEmitter.calls,
		EmitCall{From: from, Tick: tick, Events: events})
	callRecordingEmitter.mu.Unlock()
}

// EngineRetired keeps the engine that retired.
func (callRecordingEmitter *CallRecordingEmitter) EngineRetired(engine sim.StateID) {
	callRecordingEmitter.mu.Lock()
	callRecordingEmitter.retired = append(callRecordingEmitter.retired, engine)
	callRecordingEmitter.mu.Unlock()
}

// Retired returns the engines that told it they retired, in the order they did.
func (callRecordingEmitter *CallRecordingEmitter) Retired() []sim.StateID {
	callRecordingEmitter.mu.Lock()
	defer callRecordingEmitter.mu.Unlock()
	return append([]sim.StateID(nil), callRecordingEmitter.retired...)
}

// Calls returns the calls so far, in the order they were made.
func (callRecordingEmitter *CallRecordingEmitter) Calls() []EmitCall {
	callRecordingEmitter.mu.Lock()
	defer callRecordingEmitter.mu.Unlock()
	return append([]EmitCall(nil), callRecordingEmitter.calls...)
}
