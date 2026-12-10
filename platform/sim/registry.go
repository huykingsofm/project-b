package sim

import "github.com/huykingsofm/project-b/platform/config"

// StableReader is what a registry reads the states of the other engines with: the latest state
// that each engine published. A state read from it is a copy that its engine will never change
// again, so it may be read without a lock and kept; it may be a few ticks old. It returns
// ErrStateNotFound for an engine that published none.
type StableReader interface {
	Read(id StateID) (State, error)
}

// ScheduledAction is an action with the tick it is set for.
type ScheduledAction[S State] struct {
	At     uint64
	Action Action[S]
}

// ActionRegistry is what an action of a state of type S is given besides the state: what it wants
// done
// outside the state of its engine, and how to read what the other engines published. The engine
// that owns the state reads it when the plan is done.
type ActionRegistry[S State] struct {
	Outbox

	// what an action knows: the ID of the state of the engine, the tick that the registry is used
	// at, and a reader of the states of the other engines
	Me     StateID
	Tick   uint64
	Stable StableReader
	// StartConfig is the configuration that Config gives until the coordinator engine has published
	// its state: the one the cluster started with
	StartConfig config.ReadOnlySnapshot

	// what an action asks for, until the engine takes it: the actions to schedule, and the requests
	// to the cluster
	scheduledActions []ScheduledAction[S]
	directives       []DirectiveRequest
}

// Config returns the configuration that the engine of the tick reads: the snapshot in the copy of
// the coordinator engine that the engine first read in the tick, so every action of the tick sees
// one configuration, or the one the cluster started with when the coordinator engine has not
// published yet.
func (actionRegistry *ActionRegistry[S]) Config() config.ReadOnlySnapshot {
	if actionRegistry.Stable != nil {
		if cs, err := actionRegistry.Get[*CoordinatorState](CoordinatorStateID); err == nil {
			return cs.Snapshot()
		}
	}
	return actionRegistry.StartConfig
}

// Begin sets the tick that the registry is used at.
func (actionRegistry *ActionRegistry[S]) Begin(tick uint64) { actionRegistry.Tick = tick }

// Send puts a message for the state with the ID in the outbox. Its actions are actions of the
// type T of that state, so an action cannot be sent to a state it was not written for.
func (actionRegistry *ActionRegistry[S]) Send[T State](to StateID, onFail OnFail,
	actions ...Action[T]) {
	actionRegistry.Add(NewActionMessage(to, onFail, actions...))
}

// Get returns the latest state that the engine with the ID published, as a T: the Go type of the
// state, or an interface of its read methods, which is how an action is kept from changing a state
// that is not its own. It returns ErrStateNotFound when no state of the ID was published, and
// ErrStateWrongType when the state is not a T. What it returns may be a few ticks old, and the
// first state of an ID that an engine reads in a tick is the one it reads again until the tick is
// over.
func (actionRegistry *ActionRegistry[S]) Get[T any](id StateID) (T, error) {
	var zero T
	got, err := actionRegistry.Stable.Read(id)
	if err != nil {
		return zero, err
	}
	typed, ok := any(got).(T)
	if !ok {
		return zero, ErrStateWrongType
	}
	return typed, nil
}

// ToSelf sets an action to run in the next tick of the engine. It is not sent through a channel:
// the engine puts it in its scheduler when the tick is over.
func (actionRegistry *ActionRegistry[S]) ToSelf(action Action[S]) {
	actionRegistry.ToSelfAt(actionRegistry.Tick+1, action)
}

// ToSelfAt sets an action to run at a tick of the engine. An action that knows when it may run, a
// wait for a later moment, is set for exactly that tick and not tried again at every tick
// in between. A tick that is not in the future is the next one.
func (actionRegistry *ActionRegistry[S]) ToSelfAt(tick uint64, action Action[S]) {
	actionRegistry.scheduledActions = append(actionRegistry.scheduledActions,
		ScheduledAction[S]{At: tick, Action: action})
}

// RequestCreateEngine asks the cluster to make an engine of a state of type T from the state and
// the actions that it runs once at its first tick (an action that is to run again sets itself
// again). The state has no ID: the cluster gives the engine one. Nothing is done while the actions
// run: the engine hands the request to its cluster when the tick is done, before it sends the
// messages of the tick, and the cluster answers it with a directive that the state of this
// registry takes at the start of a tick (DirectiveHandler), with the tag. The state that is to
// list the new engine is changed by that answer, as for any other change of a state (R12): the
// request only makes the engine. The state is the engine's from now on: the caller does not
// change it after.
func (actionRegistry *ActionRegistry[S]) RequestCreateEngine[T State](tag []byte, st T,
	start ...Action[T]) {
	actions := make([]BaseAction, len(start))
	for i, a := range start {
		actions[i] = a
	}
	actionRegistry.RequestCreateEngineOf(tag, st, actions)
}

// RequestCreateEngineOf is RequestCreateEngine for a state and actions that are known as what they
// are in every type: the actions must be actions of the type of the state, and the cluster answers
// with a failure when one is not.
func (actionRegistry *ActionRegistry[S]) RequestCreateEngineOf(tag []byte, st State,
	start []BaseAction) {
	actionRegistry.directives = append(actionRegistry.directives, DirectiveRequest{
		Kind: DirectiveCreateEngine, Tag: tag, State: st, StartActions: start,
	})
}

// RequestRetireEngine asks the cluster to retire the engine with the ID, and to answer with the
// tag.
// Nothing is done while the actions run: the engine hands the request to its cluster when the tick
// is done, and the cluster retires the engine between two ticks of it. The state that holds the ID
// is changed by the action, as for any other change of a state (R12): the request only ends the
// engine.
func (actionRegistry *ActionRegistry[S]) RequestRetireEngine(id StateID, tag []byte) {
	actionRegistry.directives = append(actionRegistry.directives, DirectiveRequest{
		Kind: DirectiveRetireEngine, Tag: tag, Target: id,
	})
}

// TakeDirectiveRequests returns what the actions of this tick asked of the cluster, in the order
// they asked, and forgets it.
func (actionRegistry *ActionRegistry[S]) TakeDirectiveRequests() []DirectiveRequest {
	out := actionRegistry.directives
	actionRegistry.directives = nil
	return out
}

// TakeSelf returns what the engine set for itself in this tick, in the order it was set.
func (actionRegistry *ActionRegistry[S]) TakeSelf() []ScheduledAction[S] {
	self := actionRegistry.scheduledActions
	actionRegistry.scheduledActions = nil
	return self
}

// Outbox is what an engine wants to send in a tick. Nothing is sent while the actions run: the
// engine sends the messages, in the order they were put here, when the plan is done.
type Outbox struct{ messages []Message }

// Add puts a message in the outbox.
func (outbox *Outbox) Add(message Message) { outbox.messages = append(outbox.messages, message) }

// Take returns the messages and empties the outbox.
func (outbox *Outbox) Take() []Message {
	out := outbox.messages
	outbox.messages = nil
	return out
}
