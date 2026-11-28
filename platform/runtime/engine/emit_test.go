package engine_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/platform/runtime/engine/emittertest"
	"github.com/huykingsofm/project-b/platform/runtime/testkit"
)

func TestAnEngineCallsItsEmitterAtEveryTickWithNoEventsAsWell(t *testing.T) {
	emitter := &emittertest.CallRecordingEmitter{}
	env := testkit.NewToyEnv(t)
	env.Emitter = emitter
	e := engine.NewEngine(testkit.NewToyStateAtTick(40), 7, env)
	for range 3 {
		if err := e.Step(); err != nil {
			t.Fatal(err)
		}
	}
	calls := emitter.Calls()
	if len(calls) != 3 {
		t.Fatalf("the emitter was called %d times in 3 ticks, want 3", len(calls))
	}
	for i, call := range calls {
		if call.From != 7 || call.Tick != uint64(41+i) || len(call.Events) != 0 {
			t.Fatalf("call %d is from %v at tick %d with %d events, want 7 at tick %d with none",
				i, call.From, call.Tick, len(call.Events), 41+i)
		}
	}
}
