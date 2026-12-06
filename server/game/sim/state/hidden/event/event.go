// Package event holds the events of the hidden engine: what the adapters of the game should know of
// a tick. No client is told of them, so they declare no audience. The events of the other scopes
// are their own, so the same name in two of them is not a clash.
package event

import "github.com/huykingsofm/project-b/server/game/sim/state"

// The IDs of the events.
const (
	CharacterHiddenID ID = iota + 1
	CharacterShownID
	CharacterRemovedID
)

// ID names a kind of event of the hidden engine. The numbers count up from 1 and 0 is no event. A
// new event is added at the end of the list, and a number is never changed or reused.
type ID uint16

// Event is one thing that happened to the state of the hidden engine in a tick.
type Event interface {
	ID() ID
}

// CharacterHidden says that the hidden engine holds the character, which its player plays.
type CharacterHidden struct {
	CharacterID state.CharacterID
	PlayerID    state.PlayerID
}

func (CharacterHidden) ID() ID { return CharacterHiddenID }

// CharacterShown says that the hidden engine let the character go, to a zonelayer.
type CharacterShown struct {
	CharacterID state.CharacterID
	PlayerID    state.PlayerID
}

func (CharacterShown) ID() ID { return CharacterShownID }

// CharacterRemoved says that the hidden engine took the character out of the world for good.
type CharacterRemoved struct {
	CharacterID state.CharacterID
	PlayerID    state.PlayerID
}

func (CharacterRemoved) ID() ID { return CharacterRemovedID }
