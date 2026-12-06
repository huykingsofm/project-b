# Delivery of events

`platform/runtime/delivery`. Carries what the engines emit to the connections of the clients, whatever the game is: no network and no game. A gateway reads what it gives each connection, and an adapter of the game says what the events, the channels and the tags are. Design: [decisions](../plan/en/decisions.md#how-events-reach-clients); the wire: [protocol](../plan/en/protocol.md).

## Entry points

| Call | What it does |
|---|---|
| `delivery.NewHub(config)` | makes a `Hub`; an error when a port of the game or the copies are missing |
| `hub.Run(ctx)` | handles the events, claims and requests in order until the context ends, and starts the goroutine that answers the requests for a state; at the end it handles what was sent before, closes every connection with `ErrHubStopped` and frees its claims |
| `hub.Emit(from, tick, events)` | what an engine gives its events to: the `engine.Emitter` of the cluster; called at every tick, with no events as well; never waits |
| `hub.EngineRetired(engine)` | an engine retired: every connection that subscribed to it is told `UnsubscribedFrame`, and the game forgets it (`TagTracker.ApplyEngineRetirement`); an engine tells the emitter that has this method when it retires (`engine.EngineRetirementListener`), and the hub is that emitter |
| `hub.Open()` | makes a `Connection`; one made after the hub stopped is closed with `ErrHubStopped` |
| `hub.Close(c)` | closes it at once (`ErrConnectionClosed`), frees its claims at once, and drops its subscriptions |
| `hub.Takeover(c, claims)` | gives the claims to the connection, all or none (an error that wraps `ErrClaimKindHeld`, or `ErrHubStopped`), and takes each from the connection that holds it: that connection is closed with `ErrReplaced`, the game is told nothing of the claims that were taken, and is told of the others that it still held; from the next event of the stream the connection subscribes to what the game says its claims subscribe to |
| `hub.Holder(claim)` | the connection that holds the claim |
| `hub.RequestState(c, engine, generation, minTick)` | asks for a state; the answer is a `StateReadyFrame` or a `StateRefusedFrame` in the queue of the connection |
| `hub.Backlog()` | what waits to be handled |
| `c.Out()`, `c.Done()`, `c.Err()` | the frames the hub gave the connection, in order; closed when it is closed; why (`ErrQueueFull`, `ErrConnectionClosed`, `ErrReplaced`, `ErrHubStopped`) |
| `block.Count()`, `block.Size()`, `block.AppendTo(dst)` | how many events a block holds, how many bytes their entries are, and the entries put one after the other at the end of `dst`: a block holds the numbers of its events and refers to the entries of the tick, which are encoded once and shared by every block that holds them; every connection that subscribes to the channel gets the same block |

## What the game gives (`HubConfig`)

| Port | Method | Called |
|---|---|---|
| `ClaimObserver` | `ClaimsReleased(claims)` | when a connection that held claims is closed (by its owner, because its queue was full, or because a newer connection took its place); not when the hub stops, nor for a connection with no claim |
| `TagTracker` | `ApplyEvent(from, event) []ClaimKey`; `ApplyEngineRetirement(engine) []ClaimKey` | `ApplyEvent` for every event of every engine, in order, on the goroutine of the hub; `ApplyEngineRetirement` when an engine retired; both return the claims whose tags changed |
| `SubscriptionMaker` | `ChannelsOf(claims) []Channel` | when a connection opens, is given claims, or a claim it holds changed; the channels it subscribes to |
| `EventRouter` | `Resolve(from, event) []ChannelKey` | for every event; the channels of the engine it belongs to |
| `EventEncoder` | `EncodeEvent(from, number, event) []byte` | once for an event, and only when a connection subscribes to one of its channels; it returns the event with its number in the tick as an entry of a frame, which the hub joins with the others without looking inside; no bytes for an event that a client is never told, which the hub leaves out |
| `ViewBuilder[V]` | `ViewerOf(claims) V`; `BuildState(from, copy, viewer) ([]byte, error)` | `ViewerOf` on the goroutine of the hub when a request is taken; `BuildState` off it, on an immutable copy |
| `stable.LatestCopySource` | `LatestCopy(id) sim.State` | where the copies of the engines are read: the state store of the cluster; the hub and the directory are not engines and are not replayed, so there is no reader or tick to name |

## What a connection is given (`Frame`)

| Frame | Meaning |
|---|---|
| `SubscribedFrame{Engine, Generation}` | it subscribes to the engine, or what it subscribes to in it changed |
| `UnsubscribedFrame{Engine}` | it does not subscribe to the engine any more |
| `TickFrame{Engine, Tick, Generation, Blocks}` | one tick of the engine: the blocks of its channels that had events; no block is a beat |
| `StateReadyFrame{Engine, Generation, Tick, View}` | the state it asked for, from the copy at `Tick` |
| `StateRefusedFrame{Engine, Generation, Reason}` | a request that was not taken (`ErrStaleGeneration`, `ErrTooFarAhead`), not answered in time (`ErrStateTimedOut`), or whose state could not be made (`ErrStateNotMade`) |

## Rules

- One goroutine and one queue handle every event, claim, open, close and request, in the order they came.
- A change of subscriptions takes effect at the next `Emit` handled: the frame of the tick that caused it is built with the old channels.
- A connection has a generation for each engine, which goes up when it starts to subscribe to the engine or a channel is added or removed; a request of another generation is refused, and a repeated one is ignored.
- A request for a state waits at most `StateWait` for the published copy to reach `minTick`; a round of `StateEvery` makes at most `StateBuildsPerRound` states; a `minTick` more than `StateMaxTicksAhead` above the latest tick of the engine is refused.
- A client drops every frame with a tick up to the tick of its state, those it kept and those that come: the copy can be published before the hub has handled the events up to its tick.
- The queue of a connection holds `QueueSize` frames; a connection that does not read is closed at once (`ErrQueueFull`) and the hub drops its subscriptions and claims. The queue from the engines has no limit: above `BacklogWarnAt` it is a warning ([logged problems](logged_problems.md#queues-with-no-limit)).
- A copy behind its engine by more than `CopyLagWarnTicks`, a state not ready in time, and a state that could not be made are warnings, and nothing is dropped for them.
- The events of a block are never changed after it is made, so every connection that subscribes to the channel gets the same block.

## Tests

- `TestAClientThatKeepsTheFramesAsksForAStateAndAppliesTheRestLosesNoEvent`: a client that follows the protocol, joining at any tick, with the copy up to three ticks behind the engine, ends with the number of events that were emitted.
- `TestAConnectionThatDoesNotReadIsClosedAndTheOthersGoOn`: a full queue closes only its connection.
- `TestAnEventThatNoConnectionSubscribesToIsNotEncoded`, `TestTheEventsOfAChannelAreOneBlockSharedByEveryConnectionThatSubscribes`: an event is encoded once and its block shared.
- `TestAnEngineThatRetiresIsLetGoOfByEveryConnectionThatSubscribedToIt`, `TestWhenTheHubStopsItHandlesWhatWasSentClosesEveryConnectionAndFreesItsClaims`: an engine that retires and a hub that stops.
- Benchmarks: [delivery](benchmark/delivery.md).

## The game's side

`server/adapters/deliverygame` implements the ports of this game; its `ClientEncoder` (the bytes of an event and of a view) is given by `protobufencoder` ([protocol](protocol.md)).

| Part | What it does |
|---|---|
| `PlayerClaimKey(id)` | the one claim of a connection: the person who plays (`state.PlayerClaimKind`); the character that it plays is found from the events of the world, not from a second claim |
| `CharacterDirectory` | which character each player plays (a bimap), and for each character its zone and its zonelayer (the tags `ZoneTagKind`, `ZoneLayerTagKind`), and, in the `zonelayer.Viewers` of each zonelayer, where its body is and how far it sees; read from the published copies of the world, of its hidden engine and of the zonelayers before `Cluster.Run` (`LoadFromCopies`, which also returns the characters that a person plays), then kept by the events of the world, of the hidden engine (which characters are hidden: `IsHidden`, `HiddenCharacterIDs`) and of the zonelayers (`ApplyEvent`, which the hub calls for each event before it asks where the event goes, so the places are the ones of the zonelayer when it emitted the event; it returns the players whose claims changed). It also keeps who sees each entity that moved, from the events of sight (`WatchersOfMove`); any goroutine may read the places (the gateway does) |
| `Game.ApplyEvent` | `CharacterDirectory.ApplyEvent`, and the claims on the players it changed; then the sender of the released characters sees the event |
| `Game.ClaimsReleased` | the sender of the released characters removes or hides the character of a person whose connection is gone |
| `ReleasedCharacterSender` | looks after the character of a player that no connection holds. What is done comes from a table by the kind of its account (`releaseOperationByKind`, R0): a guest's character is hidden (`ZoneLayerCharacterHideCommand`), and the character of a temporary account, or of a player with no account (it was deleted before the claims were released), is removed (`ZoneLayerCharactersRemoveCommand`); an account that cannot be read is taken for a guest, so a character that is kept is never lost. The kind and the link of a player to its character come through the port `Accounts` (`KindOf`, `LinkCharacter`), which `cmd/game` joins to the service of the accounts. A character that is hidden already is removed from the hidden engine (`HiddenCharacterRemoveCommand`: a character that never joined) or, for a guest, left as it is. An operation that has no engine to ask (the character is on its way to another engine, or the world has not said yet which character the player plays) stays pending, is asked of the zonelayer the character enters (or of the hidden engine, when `CharacterHidden` comes for a pending removal), and is forgotten when `CharacterLeft{LeftTheWorld}`, `PlayerLeft`, `CharacterHidden` (for a hide) or `CharacterRemoved` says it is done. `PlayerCharacterCreated` links the player to its character in the accounts; for a player that no connection holds (it asks the hub, `SetClaimHolders`) the character is released at once. A character is shown by its player (`JoinWorld`), never here, but for one race: a character whose hide was pending and that is hidden while a connection holds its player again is shown at once (`HiddenCharacterShowCommand`), since the `JoinWorld` of that player found it still in its zonelayer. A refusal is a warning. `SettlePlayedCharacters` is for the start of the server, with what `LoadFromCopies` returns: the characters in the zonelayers, and the hidden ones that are not a guest's, which are removed |
| `deliverygamecluster.CharacterCommandSender` | the `CharacterCommandSender` on a cluster: `SendRemoval` and `SendHide` give the zonelayer `ZoneLayerCharactersRemoveCommand` and `ZoneLayerCharacterHideCommand`, `SendShow` and `SendHiddenRemoval` give the hidden engine `HiddenCharacterShowCommand` and `HiddenCharacterRemoveCommand`; it is given the cluster when it exists (`SetCluster`) |
| `Game.ChannelsOf` | the world, the zone and the zonelayer of the character that the player plays: in each, the channel for everyone, the one of the character and the one of the person; there is no channel of a cell ([sight](sight.md)) |
| `Game.ApplyEngineRetirement` | the directory forgets where the characters were that were in a zonelayer or zone that retired, and the claims on their players are returned, so the hub changes what their connections subscribe to |
| `Game.Resolve` | the channels of an event from its audience: everyone goes to the public channel; whoever sees some positions is, in a zonelayer, the channel of each character whose sight reaches one of them (`CharactersSeeing`), and the move of an entity the characters in `WatchersOfMove`; a list of characters or of persons goes to the channel of each. The list that it gives is kept and given again for the next event, so the hub reads it before it asks for another |
| `Game.ViewerOf`, `Game.BuildState` | the tags of the claims, and `View(tags)` of the published copy, written by the `ClientEncoder` |

- Tests: `TestTheCharacterDirectoryThatTheEventsKeepIsTheOneThatIsReadFromTheCopies`, and the connection of a character that is told its world, zone and zonelayer, and moves with it through an exit, on the test world and a running hub; a player with no account taken out when its connection closes, one whose connection closes while it takes an exit, a character that no person plays that stays; a guest hidden when its connection closes and back at its place when it is held again, one held again before it is hidden, and the start of the server, which removes or hides by the account.
- Benchmarks: [deliverygame](benchmark/deliverygame.md).
