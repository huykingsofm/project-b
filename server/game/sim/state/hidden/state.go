// Package hidden holds the state of the hidden engine: the characters that a player plays and that
// no connection holds. A character there stands nowhere and does nothing; its times are the
// milliseconds left (zonelayer.Character.Leave), and the real time that passes while it is hidden
// is taken off them when it is shown (zonelayer.Character.Elapse). It follows the same rules as
// the other states: data and nothing else, changed only through its own methods, with events of
// its own.
package hidden

import (
	"time"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/hidden/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/stablemap"
)

// From is where a hidden character stood: the zone, and the zonelayer and the position it comes
// back to. A new character stood nowhere: its zone is the one it starts in, with no zonelayer (0).
type From struct {
	ZoneID      sim.StateID
	ZoneLayerID sim.StateID
	Position    state.Vec
}

// HiddenCharacter is a character that the hidden engine holds, where it stood, and the real time
// it was hidden at (0: the clock of its zonelayer was never set).
type HiddenCharacter struct {
	Character                zonelayer.Character
	From                     From
	HiddenAtUnixMilliseconds uint64
}

// Clone returns a copy that shares nothing with the hidden character.
func (hiddenCharacter HiddenCharacter) Clone() HiddenCharacter {
	hiddenCharacter.Character = hiddenCharacter.Character.Clone()
	return hiddenCharacter
}

// Encode writes the hidden character.
func (hiddenCharacter HiddenCharacter) Encode(writer *binary.Writer) {
	hiddenCharacter.Character.Encode(writer)
	writer.Uvarint(uint64(hiddenCharacter.From.ZoneID))
	writer.Uvarint(uint64(hiddenCharacter.From.ZoneLayerID))
	hiddenCharacter.From.Position.Encode(writer)
	writer.Uvarint(hiddenCharacter.HiddenAtUnixMilliseconds)
}

// Hash works the hidden character into a hash.
func (hiddenCharacter HiddenCharacter) Hash(hasher *sim.Hasher) {
	character := hiddenCharacter.Character
	character.Hash(hasher)
	hasher.U64(uint64(uint32(character.Health())))
	hasher.U64(uint64(uint32(character.Energy())))
	hasher.U64(uint64(hiddenCharacter.From.ZoneID))
	hasher.U64(uint64(hiddenCharacter.From.ZoneLayerID))
	hasher.U64(uint64(uint32(hiddenCharacter.From.Position.X)))
	hasher.U64(uint64(uint32(hiddenCharacter.From.Position.Y)))
	hasher.U64(hiddenCharacter.HiddenAtUnixMilliseconds)
}

// State is the state of the hidden engine.
type State struct {
	// Data.
	worldID    sim.StateID
	tick       uint64
	tickMs     uint32      // how long a tick of the engine is, in milliseconds (0: not told)
	clock      state.Clock // the real time of a tick, which what is outside the game sets
	characters stablemap.Map[state.CharacterID, HiddenCharacter]

	// Events: not data, never cloned.
	events sim.Events[sim.Event]
}

// NewState makes the state of a hidden engine of the world, which holds no character.
func NewState(worldID sim.StateID) *State { return &State{worldID: worldID} }

// WorldID is the ID of the world that the hidden engine is of.
func (hiddenState *State) WorldID() sim.StateID { return hiddenState.worldID }

// AdvanceTick takes the state to the next tick.
func (hiddenState *State) AdvanceTick() { hiddenState.tick++ }

// Type is the type of the state of a hidden engine.
func (hiddenState *State) Type() sim.StateType { return state.HiddenType }

// Tick is the tick that the state is at.
func (hiddenState *State) Tick() uint64 { return hiddenState.tick }

// TickPeriod is how long a tick of the engine of this state is, or 0 when the state was given none
// and its engine ticks at the period of the cluster.
func (hiddenState *State) TickPeriod() time.Duration { return state.PeriodOf(hiddenState.tickMs) }

// TickMs is the length of a tick in milliseconds: 0 when the state was given none.
func (hiddenState *State) TickMs() uint32 { return hiddenState.tickMs }

// WithTickMs gives the state the length of a tick of its engine, in milliseconds, and returns it.
func (hiddenState *State) WithTickMs(milliseconds uint32) *State {
	hiddenState.tickMs = milliseconds
	return hiddenState
}

// SyncClock sets the clock of the state: now, at its tick, it is unixMs milliseconds since 1970.
func (hiddenState *State) SyncClock(unixMs uint64) {
	hiddenState.clock = state.Clock{UnixMs: unixMs, Tick: hiddenState.tick}
}

// WithClock gives the state a clock, and returns it: what an engine is made with, from the clock
// of the engine that asked for it.
func (hiddenState *State) WithClock(clock state.Clock) *State {
	hiddenState.clock = clock
	return hiddenState
}

// UnixMsAt is the real time of a tick of the state, in milliseconds since 1970, by its clock: 0
// when it was never set.
func (hiddenState *State) UnixMsAt(tick uint64) uint64 {
	return hiddenState.clock.UnixMsAt(tick, hiddenState.tickMs)
}

// Clone returns a copy of the data that shares nothing with the state, and has no event: what the
// engine publishes for the other engines to read.
func (hiddenState *State) Clone() sim.State { return hiddenState.clone() }

// TakeEvents returns the events of the tick and empties them.
func (hiddenState *State) TakeEvents() []sim.Event { return hiddenState.events.Take() }

// HideCharacter keeps the character, and says so (CharacterHidden). A character that it holds
// already is not changed.
func (hiddenState *State) HideCharacter(hiddenCharacter HiddenCharacter) {
	character := hiddenCharacter.Character
	if hiddenState.characters.Has(character.CharacterID()) {
		return
	}
	hiddenState.characters.Set(character.CharacterID(), hiddenCharacter)
	hiddenState.events.Add(event.CharacterHidden{
		CharacterID: character.CharacterID(), PlayerID: character.PlayerID(),
	})
}

// ShowCharacter lets the character go and returns it, and says so (CharacterShown); false when it
// holds no such character.
func (hiddenState *State) ShowCharacter(characterID state.CharacterID) (HiddenCharacter, bool) {
	hiddenCharacter, ok := hiddenState.characters.Get(characterID)
	if !ok {
		return HiddenCharacter{}, false
	}
	hiddenState.characters.Delete(characterID)
	hiddenState.events.Add(event.CharacterShown{
		CharacterID: characterID, PlayerID: hiddenCharacter.Character.PlayerID(),
	})
	return hiddenCharacter, true
}

// RemoveCharacter takes the character out for good, says so (CharacterRemoved), and reports
// whether it held it.
func (hiddenState *State) RemoveCharacter(characterID state.CharacterID) bool {
	hiddenCharacter, ok := hiddenState.characters.Get(characterID)
	if !ok {
		return false
	}
	hiddenState.characters.Delete(characterID)
	hiddenState.events.Add(event.CharacterRemoved{
		CharacterID: characterID, PlayerID: hiddenCharacter.Character.PlayerID(),
	})
	return true
}

// CharacterByID returns the hidden character, in a copy that shares nothing with the state.
func (hiddenState *State) CharacterByID(characterID state.CharacterID) (HiddenCharacter, bool) {
	hiddenCharacter, ok := hiddenState.characters.Get(characterID)
	if !ok {
		return HiddenCharacter{}, false
	}
	return hiddenCharacter.Clone(), true
}

// CharacterIDs returns the characters that the state holds, in the order they were hidden, in a
// slice made for the caller.
func (hiddenState *State) CharacterIDs() []state.CharacterID {
	ids := make([]state.CharacterID, 0, hiddenState.characters.Len())
	for id := range hiddenState.characters.All() {
		ids = append(ids, id)
	}
	return ids
}

// CharacterCount is how many characters the state holds.
func (hiddenState *State) CharacterCount() int { return hiddenState.characters.Len() }

// Encode writes the data of the state. The events are not data (R9) and are not written.
func (hiddenState *State) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(hiddenState.worldID))
	writer.Uvarint(hiddenState.tick)
	writer.Uvarint(uint64(hiddenState.tickMs))
	hiddenState.clock.Encode(writer)
	writer.Uvarint(uint64(hiddenState.characters.Len()))
	for _, hiddenCharacter := range hiddenState.characters.All() {
		hiddenCharacter.Encode(writer)
	}
	return nil
}

// Hash returns a number that depends on the data of the state and on nothing else.
func (hiddenState *State) Hash() uint64 {
	hasher := sim.NewHasher()
	hasher.U64(uint64(hiddenState.worldID))
	hasher.U64(hiddenState.tick)
	hasher.U64(uint64(hiddenState.tickMs))
	hiddenState.clock.Hash(&hasher)
	for _, hiddenCharacter := range hiddenState.characters.All() {
		hiddenCharacter.Hash(&hasher)
	}
	return hasher.Sum()
}

// clone returns a copy of the data, with an empty event.
func (hiddenState *State) clone() *State {
	return &State{
		worldID: hiddenState.worldID,
		tick:    hiddenState.tick,
		tickMs:  hiddenState.tickMs,
		clock:   hiddenState.clock,
		characters: hiddenState.characters.CloneFunc(
			func(hiddenCharacter HiddenCharacter) HiddenCharacter {
				return hiddenCharacter.Clone()
			},
		),
	}
}
