package sim

import (
	"math/rand/v2"

	"github.com/huykingsofm/project-b/platform/config"
)

// MaxDepth is how many actions deep a chain may go: an action that adds another action to the plan
// gives it a depth one more than its own, and past this the chain is cut. An action that comes from
// a command or a message is at depth 0.
var MaxDepth = config.NewVar[int]("action.max_depth", config.Range(1, 16))

// MaxAttempts is how many times a message that could not be delivered is sent again.
var MaxAttempts = config.NewVar[int]("bounce.max_attempts", config.Range(1, 20))

// Context is what an action sees of the world outside its state while it runs: the ID of its
// engine (a state does not know its own ID: it belongs to the engine), the tick of its engine and
// the random numbers of its engine. The configuration is read from the registry
// (Registry.Config). There is no system clock: time is the tick count, so a run can be repeated.
type Context struct {
	Self StateID
	Tick uint64
	Rand *rand.Rand
}
