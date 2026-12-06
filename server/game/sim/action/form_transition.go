package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// formTriggerKind is a way for a character to leave its form: a number of a register that only
// grows.
type formTriggerKind uint8

const (
	// hitsTakenFormTrigger is that the character took at least a limit of hits since it took its
	// form.
	hitsTakenFormTrigger formTriggerKind = iota + 1
)

// formTriggersByKind says, for each kind of trigger, whether a character has reached the limit of
// a transition of its form: a new kind is a new entry (R0).
var formTriggersByKind = map[formTriggerKind]func(
	character zonelayerstate.Character, limit int32,
) bool{
	hitsTakenFormTrigger: func(character zonelayerstate.Character, limit int32) bool {
		return int64(character.HitsTaken()) >= int64(limit)
	},
}

// formTransition is a way out of a form: the kind of trigger, the limit that the configuration
// gives it, and the form that the character takes.
type formTransition struct {
	kind    formTriggerKind
	limitOf func(configuration config.ReadOnlySnapshot) int32
	to      state.FormID
}
