package sim

import (
	"errors"
	"fmt"
	"sync"

	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// MaxLocalStateID is the greatest number that is local to a type: 2^56 - 1.
const MaxLocalStateID = 1<<56 - 1

var (
	typeNamesMu sync.RWMutex
	typeNames   = map[StateType]string{}
	namedTypes  = map[string]StateType{}
)

// ErrStateNotFound is the error of a state that no engine published, or that was retired.
var ErrStateNotFound = errors.New("sim: no engine published a state with that ID")

// ErrStateWrongType is the error of a state that was found but is not of the Go type that was asked
// for.
var ErrStateWrongType = errors.New("sim: the state is not of the type asked for")

// MapStateTypeToName gives a type of state its name, in letters, for a file or a log: a log names
// the directory of an engine after it. It is called where the type is defined, once for each type,
// when the program starts. A type has one name and a name belongs to one type, and neither is ever
// changed, because what is written to the disk carries the name; it panics for no name, for a
// second name of a type, and for a name that another type has: a program that has it cannot run
// before the owner fixes it (R10).
func MapStateTypeToName(stateType StateType, name string) {
	if name == "" {
		panic(fmt.Sprintf("the state type %d is given no name", stateType))
	}
	typeNamesMu.Lock()
	defer typeNamesMu.Unlock()
	if old, ok := typeNames[stateType]; ok {
		panic(fmt.Sprintf(
			"the state type %d is called %q already, and cannot be called %q", stateType, old, name,
		))
	}
	if other, ok := namedTypes[name]; ok {
		panic(fmt.Sprintf("the name %q is the name of the state type %d already", name, other))
	}
	typeNames[stateType] = name
	namedTypes[name] = stateType
}

// StateID names a state, whatever its type, and so names the engine that owns it and is the address
// of a message. Its 8 high bits are the StateType and its 56 low bits a number that is local to the
// type, so the type of a state is known from its ID and two states of different types never have
// the same ID. A StateID is never given again: the number of a type is counted up and not taken
// back. The ID belongs to the engine, not to the state: a state does not hold its own ID, and what
// it needs of it an action is given (Context.Self). A thing that lives inside a state, such as an
// entity, is named by a number that is local to its state.
type StateID uint64

// NewStateID makes the ID of the state of a type with a number that is local to the type, which is
// at most MaxLocalStateID.
func NewStateID(stateType StateType, local uint64) StateID {
	return StateID(uint64(stateType)<<56 | local)
}

// Type is the type of the state that has the ID.
func (stateID StateID) Type() StateType { return StateType(stateID >> 56) }

// Local is the number of the state among the states of its type.
func (stateID StateID) Local() uint64 { return uint64(stateID) & MaxLocalStateID }

// Event is something that happened in a state in a tick, for the clients. What an event is made of
// belongs to the game; the engine only hands the events of a tick to its emitter.
type Event any

// State is the state of one engine: the data that the engine owns and is the only one that changes.
// The engine runs the actions of its state, publishes a Snapshot of it at the end of every tick for
// the other engines to read, and writes it to a checkpoint.
//
// A state is data and nothing else: it holds no function, channel or connection, no ID of its own,
// and it never reaches another engine. A state of another engine is found by its StateID in a
// StableView.
type State interface {
	// Type is the type of the state. It must return the same number for every value, including a
	// nil pointer, because the type of a state is asked of its Go type alone (see StateTypeOf).
	Type() StateType
	// Tick is the tick that the state is at.
	Tick() uint64
	// AdvanceTick takes the state to the next tick, one more than the one it is at, at the start of
	// every tick: the only way its tick changes, so what counts in ticks in it counts once for each
	// tick. The engine checks that Tick says one more after it.
	AdvanceTick()
	// Clone returns a copy of the data that shares nothing with the state, and has no event. The
	// engine publishes it for the other engines to read and never changes it again.
	Clone() State
	// Hash is the hash of the data of the state.
	Hash() uint64
	// Encode writes the state whole, but not its type: Codecs.EncodeState writes that first.
	Encode(w *binary.Writer) error
	// TakeEvents returns the events of the tick and empties them.
	TakeEvents() []Event
}

// StateType names a kind of state, by a number that the game registers with the codecs: see
// Codecs.RegisterState. A number is never changed or reused, because checkpoints and the event log
// write it.
type StateType uint8

// StateTypeOf is the type of the states of the Go type S: it is asked of the zero value of S, so
// the Type of a state must not read the state.
func StateTypeOf[S State]() StateType {
	var zero S
	return zero.Type()
}

// String is the name that MapStateTypeToName gave the type, or "state type" and its number when
// it was given none.
func (stateType StateType) String() string {
	typeNamesMu.RLock()
	defer typeNamesMu.RUnlock()
	if name, ok := typeNames[stateType]; ok {
		return name
	}
	return fmt.Sprintf("state type %d", uint8(stateType))
}
