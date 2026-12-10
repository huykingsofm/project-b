package testkit

import (
	"github.com/huykingsofm/project-b/platform/runtime/engine/emittertest"
)

// Recorder is an engine.Emitter that keeps what every engine emitted, for a test to count.
type Recorder struct {
	emittertest.CallRecordingEmitter
}

// Count returns how many events of the type T were emitted, by every engine.
func (recorder *Recorder) Count[T any]() int {
	n := 0
	for _, call := range recorder.Calls() {
		for _, e := range call.Events {
			if _, ok := e.(T); ok {
				n++
			}
		}
	}
	return n
}
