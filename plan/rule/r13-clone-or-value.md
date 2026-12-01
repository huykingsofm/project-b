# R13. Every piece of data in the simulation is a value or can be cloned (hard)

Every type held in a state of the simulation (`sim/state/...`) is one of two things:

- **A value type**: it holds no pointer, slice, map, channel or function, so copying it copies everything it contains.
- **A type with a `Clone` method** that copies everything it contains, and that the `Clone` of the state calls.

Nothing in a state is shared with another state, with an engine, or with a published copy. The copy that an engine publishes at the end of a tick must stay exactly as it was while any other engine reads it.

An interface held in a state (such as `Entity`) is implemented only by value types. A change builds a new value and replaces the old one in the container; it never changes a value in place through a pointer.

## Containers

`stablemap`, `table`, `ring` and `bimap` copy their elements with `Clone` when the element type has one and by assignment when it has not (package `clone`). So the element type of a container is a value or has `Clone`: a container of a type that holds a slice or a map and has no `Clone` shares it with its copy.

## Who copies

**The one that changes data copies it first; whoever only reads it, or keeps it as it is, copies nothing.** A function never copies what it is given for its own sake.

- **In:** a function that takes a slice, a map or a pointer keeps it as it is, and says in its doc that the caller does not change it afterwards. A caller that will change the data after the call, or whose callee will change it (a state that changes the cooldowns of a character it was given), copies it before the call: `AddCharacterEntity(a.Character.Clone(), at)` in the action that makes the character enter.
- **Out:** a function that gives out data that the receiver could change and that the owner still holds gives out a copy (`Words`, `CooldownKeys`, a `View`, a published `Clone`); what the owner gave up (R12: removed first, then sent) is given as it is. A getter never gives a view of what it still holds and changes.
- **A buffer that is lent for the length of a call** (the message that the socket reads, the payload that a log reader decodes from its frame, the bytes of a command that a gateway read) is the exception: whoever keeps a part of it beyond the call copies that part.

## Crossing between goroutines

What crosses from one goroutine to another, commands, actions, messages and events, is a value, or holds only values and types with `Clone`, and is shared as it is: no one changes it after it was sent, and no one who receives it changes it.

- A command has no `Clone`. The engine keeps the command it was sent; a caller that changes it afterwards sends a copy.
- Every action is a value type: its methods are on the value, not on a pointer, so no one changes an action through the interface that holds it, and an interface may be shared. An action that changes what it holds as it runs (a run of movement that reserved its time, a shield that started) changes its own copy and sets that copy for a later tick; it never changes itself in place. Its `Clone` returns itself, or copies what it holds that is not a value (a character); a checkpoint uses it.
- An event holds what the state gave it as it is: the state does not change a slice after it put it in an event.

## Tests

- A test per state: change the state after `Clone` and the copy stays the same, and the other way round.
- `aliasing.Disjoint` finds any map, pointer or slice array that a state and its clone still share.
- `aliasing.CheckCloneable` checks the types: the types of each state, and every action and event. A new type that holds a slice or a map and has no `Clone` fails the test.
- The engines run with a caller that keeps and reads what it sent, under the race detector.

Why: the published copy is read by other goroutines while the owner goes on with the next tick, and data that two goroutines share and one of them changes is a data race, and it also breaks a replay; a copy that no one changes is only a cost.
