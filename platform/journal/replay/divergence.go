package replay

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
)

// divergences collects the first difference of each engine.
type divergences struct {
	order []sim.StateID
	first map[sim.StateID]string
	// name says what an engine is called in a difference: its type and its ID. Without it, its ID.
	name func(sim.StateID) string
}

func (divergences *divergences) add(engine sim.StateID, format string, args ...any) {
	if divergences.first == nil {
		divergences.first = map[sim.StateID]string{}
	}
	if _, has := divergences.first[engine]; has {
		return
	}
	who := fmt.Sprint(engine)
	if divergences.name != nil {
		who = divergences.name(engine)
	}
	divergences.first[engine] = who + ": " + fmt.Sprintf(format, args...)
	divergences.order = append(divergences.order, engine)
}

func (divergences *divergences) list() []string {
	var out []string
	for _, e := range divergences.order {
		out = append(out, divergences.first[e])
	}
	return out
}
