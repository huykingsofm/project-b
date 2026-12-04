package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ModifierRemovalReason is why a modifier was removed. A new reason is added at the end, and a
// number is never changed.
type ModifierRemovalReason uint8

const (
	// ModifierExpired is a modifier that ended at its tick.
	ModifierExpired ModifierRemovalReason = iota + 1
	// ModifierRemovedBySource is a modifier whose stack took it away: an item taken off.
	ModifierRemovedBySource
)

// CharacterModifierAdded says a character was given a modifier, and how many milliseconds are left
// before it ends (0: never), since a client is told a time in real time, never as a tick. Who is
// told is what the audience of the modifier says (state.ModifierAudience), worked out by the
// zonelayer when it is told.
type CharacterModifierAdded struct {
	CharacterID      state.CharacterID
	Modifier         state.Modifier
	MillisecondsLeft uint64
	Told             state.Audience
}

func (CharacterModifierAdded) ID() ID { return CharacterModifierAddedID }

// Audience is who the modifier says.
func (event CharacterModifierAdded) Audience() state.Audience { return event.Told }

// CharacterModifierRemoved says a modifier of a character was removed, and why. Who is told is the
// same as for CharacterModifierAdded.
type CharacterModifierRemoved struct {
	CharacterID state.CharacterID
	ModifierID  state.ModifierID
	Reason      ModifierRemovalReason
	Told        state.Audience
}

func (CharacterModifierRemoved) ID() ID { return CharacterModifierRemovedID }

// Audience is who the modifier says.
func (event CharacterModifierRemoved) Audience() state.Audience { return event.Told }
