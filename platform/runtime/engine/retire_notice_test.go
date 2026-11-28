package engine_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/platform/runtime/engine/emittertest"
	"github.com/huykingsofm/project-b/platform/runtime/testkit"
	"github.com/huykingsofm/project-b/platform/sim"
)

func TestAnEngineThatRetiresTellsTheEmitterThatHasTheListenerMethod(t *testing.T) {
	emitter := &emittertest.CallRecordingEmitter{}
	env := testkit.NewToyEnv(t)
	env.Emitter = emitter
	e := engine.NewEngine(testkit.NewToyStateAtTick(0), 7, env)
	if err := e.Step(); err != nil {
		t.Fatal(err)
	}
	if got := emitter.Retired(); len(got) != 0 {
		t.Fatalf("the emitter was told of %v before the engine retired", got)
	}

	e.Retire()

	if got := emitter.Retired(); len(got) != 1 || got[0] != sim.StateID(7) {
		t.Fatalf("the emitter was told of %v, want the engine 7", got)
	}
}

func TestAnEngineThatRetiresWithAnEmitterThatHasNoListenerMethodRetiresAsBefore(t *testing.T) {
	e := engine.NewEngine(testkit.NewToyStateAtTick(0), 7, testkit.NewToyEnv(t))
	e.Retire()
	if _, retired := e.IsRetired(); !retired {
		t.Fatal("the engine did not retire")
	}
}
