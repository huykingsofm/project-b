package action

import "github.com/huykingsofm/project-b/platform/config"

// hiddenTickMilliseconds is how long a tick of the hidden engine is, in the configuration of the
// world: it does nothing at a tick, so it ticks at a wide period.
var hiddenTickMilliseconds = config.NewVar[int](
	"hidden.tick_milliseconds", config.Range(1, 3_600_000),
)
