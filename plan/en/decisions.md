# Decisions of the owner

## Decided

| Topic | Decision |
|---|---|
| Phase order | The client comes early: phase 2 is a playable slice (fight, pick up, drop, monsters); the later phases run in parallel with the frontend |
| Parallel work | The owner decides by opening separate sessions and branches; the plan only states dependencies |
| Performance | 2,000 players at once on one machine (one machine is one world), p99 of a tick under 20 ms at the network layer and under 45 ms per layer; these are minimums |
| Entities | An interface: `ID`, `KindID`, `Position`, `Radius`, `BoundingBox`; collision by radius; `CharacterEntity` and `ItemEntity` first |
| Data in the simulation | Every piece of data is a value or has a `Clone` (R13) |
| Owner of data | A piece of data belongs to exactly one engine; remove first, then send; save after the tick ends (R12) |
| Items of a character | In its `Character` in the zonelayer (the inventory, the equipment, the slots of skills and of usable items), so they travel with it; the world holds no inventory (2026-12-04, [items.md](items.md)) |
| Real time in an engine | An engine has no clock of its own: what is outside the game sends each world, zone and zonelayer the real time as a command (when the server starts, new or again, and every hour), and the engine keeps it with the tick it came at (`state.Clock`); a time told to a client is worked out from it, and an engine that is made takes the clock of the one that asked for it (2026-12-05, R9, [docs/server.md](../../docs/server.md#the-real-time)) |
| Replay | No replay of a single engine; checkpoints of the whole state of some engines at a period, offset between engines to avoid CPU peaks |
| `seq` of messages | Left as it is |
| Business examples | Allowed in the code as examples, to expose a design that does not fit early; a base game can change them later |
| Protocol | Fast and light: protobuf with `buf`, binary WebSocket frames |
| Event log | An append-only file like Kafka's, with checkpoints; format as in [proposed-designs.md](proposed-designs.md); written to a file, pushed to S3 later (low priority, phase 6) |
| Recovery | Option A: every engine loads its own latest checkpoint and replays its own input; reads of another engine's state (`StableRead`) are not recorded by value, so after a failure they run against the recovered states. A verifying replay from tick 0 still uses the hash |
| Checkpoint period | A config parameter like the hash, but much rarer than the hash |
| R2 | Fixed: business examples are allowed when marked as examples and replaceable without changing the mechanism |
| Production environment | Not now; docker compose only |
| Important data | sqlite3, one adapter behind the port of its caller (`auth.Store`), replaced by Postgres only when there are many players ([accounts](accounts.md)) |
| Password hashing | argon2id; session token; authenticate once when the WebSocket opens, later messages are not authenticated again |
| Web client | TypeScript, PixiJS and Vite; stable, fast and easy to write |
| Observability | Not needed now; in the plan at low priority (phase 8) |
| Deployment | docker compose |
| Records | No ADRs in project-b; no `depguard` |
| Containers in a state | `stablemap` (stable order of visit, which is not the order of insertion after a delete), `table.Table[K, V]` (a stablemap with columns of one key or two, found by the type of their key, never changed in place), `table.PriorityQueue[V, P]` (the element says its priority itself, as a `Prioritier[P]`; elements taken by priority and then by arrival, which keeps what it held in the round, the taken included; the plan of a tick is one, and its entries say if they ran or were cancelled), `ring.Ring` for a log that only grows (the chat); no `Table` of rows |
| Entities | `Entity`, `DamageableEntity` and the list of `KindID` are common, in `state`; the entities of each state are in a package `entity` below it, built with constructors, with a codec of their own |
| Access to a state | Every field of a state, and of every value it holds, is private; a state is read and changed only through its methods, and a state implements `sim.State` with `ID()`, `Tick()` and `Clone() sim.State` |
| Platform and game | Two layers: `platform` (what any game that runs in ticks is made of: `State`, `Action[S]`, `Command[S]`, `Message`, plan, scheduler, registry, codecs, the engine `Engine[S]`, the event log and runner) and `server/game` (this game: the world, zone and zonelayer states, their actions and commands); `shared` at the root. The platform has no world, zone, zonelayer, graph or scope: every state has a `StateID` made of its `StateType` (8 high bits) and a number local to the type (56 bits), so it is unique among all states and says its type (the address of a message and the key of a read); a state holds no ID of its own (it is the engine's: `Context.Self`); each state keeps the IDs of the states it needs, and the world lists them all; an `EntityID` is the number that the state that holds it counted; an action reads another state with `Registry.Get[T](id)`; the codecs are registers that the game fills and puts in `Environment`, with the registry that makes its engines, and a log file is named after the name of the type of its state and the ID, with the number of the type in its meta |
| Engines made and ended | No engine comes from nothing: every engine but the coordinator engine (the former configuration engine) is made by a request of another engine, and the coordinator engine takes a command for an admin to ask the cluster to make or to end an engine. A request is complete only when the engine that asked has taken the response, and the cluster remembers nothing of what it served |
| Directives | A directive router of its own carries the requests, the responses and the acknowledgements, asynchronously: nothing is dropped when a queue is full; the cluster takes them in a periodic task (`RunPeriodicTasks`); the engine that is made is outside the message router and not run until its creator says it took the response |
| Records of a new engine | `Init` (tick 1, the state as it was made, depends on the request of its creator) and `Started` (tick 2, depends on the tick at which the creator took the response); the response of the cluster depends on `Init`. An engine with `Init` only is kept when the request is no longer waiting and dropped when it still waits |
| Ending an engine | The cluster answers after the engine is closed, with the tick of its `Retired`, and the response depends on it; an engine that ends itself gets no response; ending an engine that is gone answers false |
| IDs of engines | The orchestrator (an object of the cluster, for its coordination, not the coordinator engine) holds the highest ID of each type in a file of its own and provides the IDs to the cluster; an engine above it is not valid; the numbers between are never given again; when the file is lost or damaged the recovery stops with an error |

## Still open

Nothing blocks the work that is planned now. The choices below are for later, when monsters and other NPCs are built (phase 9); each needs the owner's decision first.

### Telling clients what changed (priority high, near future)

What is already decided: every event declares its audience; positions, radii and distances are in units and only the map knows tiles (a tile is 64 units, a power of two, so scaling and dividing by a tile can be shifts); speed belongs to the character and is in units a tick; an entity ID stays one counter for each scope, with no slot and no generation (a command is addressed to its zonelayer by the session, and events and fields say which scope an ID is of).

The problem: with N entities that move and V viewers in the same crowd, telling every viewer about every move costs N times V per tick. A layer holds about 150 characters, so one crowded layer is up to 22,500 deliveries a tick, and it grows with everything that moves (monsters, projectiles). Units do not add events (an entity already moves once a tick); they make every position different, so a move is less often the same as the one before.

| Choice | Options | What it changes |
|---|---|---|
| Who sees what | A grid of points: each entity and each character is filed in the cell of its position, and the viewers that see a position are found in the cells that the farthest sight reaches | The cost drops from N times V to about N times the viewers near a position, and fewer still when a cell lies wholly inside or outside a circle; built in phase 3 ([sight](../../docs/sight.md)) |
| Moves | One `EntityMoved` per entity per tick (first `From`, last `To`) instead of one per step | Fewer events when several actions move the same entity |
| Send rate | Near entities every tick, far ones every few ticks | Bandwidth and CPU in a crowd, at the price of rougher far movement |
| Visible limit | A viewer is told about at most M entities, the nearest or the most relevant | A hard bound on the cost per viewer |
| Crowds | Events per cell in a crowd are sent as one snapshot of positions that changed, not as many events | Cheaper for a mass fight, more work to design |
| Who is known | Each viewer keeps the set of entities it already knows, so entering and leaving sight is a difference of sets | Correct appear and disappear |
| Packets | One packet per viewer per tick | Network cost and the protocol |
| Different views | Two events with two audiences (decided as the default; see the phase text) | The no-leak test, and every response stays shared |

### How events reach clients

Status: agreed (owner, 2026-11-28), except what is marked pending approval. It replaces the first version of this section, in which the engine wrote the channels itself when it emitted. The wire is in [protocol.md](protocol.md), the parts to build are in [proposed-designs.md](proposed-designs.md#early-playable-slice-phase-2).

Every event declares its audience, and an audience resolves to channels. This is the mechanism that carries the events to the connections, whatever the game is: the platform has the mechanism, and the game says only what its events, its channels and its tags are.

**Words**

| Word | What it is |
|---|---|
| Subject | a thing with a name that lasts and that a connection may hold: a character, with the key `CharacterID`; others later. It is not an entity: an `EntityID` names a body in one state, and a character that goes to another zonelayer gets another one |
| Tags | what is true of a subject now, as pairs `(kind, number)`: `layer 5`, `zone 1`, `sect 9`. They belong to the game; the platform never reads them |
| Claim | a connection holds a subject alone: a subject has one connection, and a connection holds one subject of each kind. The tags of a connection are the tags of the subjects it holds |
| Channel | an engine and a key (`public`, `private to character 7`, later `cell` and `sect`). The events of one tick that belong to it are one block |
| Block | the events of one channel at one tick, encoded once: the same bytes go to every connection that subscribes to the channel |
| Beat | what the dispatcher gets from an engine at every tick, with or without events: the engine and the tick |
| Generation | a number for a connection and an engine; it goes up whenever the channels that the connection subscribes to in that engine change |
| TagDirectory | the table `subject → tags`, kept by the adapter of the game |

**The pieces**

| Piece | Where | Knows |
|---|---|---|
| Delivery | `platform/runtime/delivery` | connections, claims (keys it never reads), channels, blocks, generations, the queue of requests for a state; no network and no game |
| Gateway | `server/gateway` | WebSocket, frames, the heartbeat, the limits of what a client sends; it logs in through `server/service/auth`, takes the claims for the connection and gives the commands to the adapter; no game |
| Service | `server/service/<name>` | what the server keeps of its people, one service for each thing, with its own data (R12): `auth` is the login and the accounts (a temporary account, a guest), with its store behind a port of its own (sqlite3, [accounts](accounts.md)); the gateway uses a service directly (R1) |
| Adapter of the game | `server/adapters/` | the game: the TagDirectory, `ApplyEvent`, `ChannelsOf`, `Resolve`, `Encode` (of events and of views), the commands that it sends into the game; it manages no connection |

**The way of an event**

```
engine (a goroutine of its own)
  end of a tick:  Emit(engine, tick, events)   every tick, with no events as well
                  Publish(copy of the state)   may be asynchronous
        |
        v   one FIFO queue with no limit (channels.Unbounded)
DISPATCHER of delivery (one goroutine)
  for each Emit:
    1  adapter.ApplyEvent(engine, event)    the tags of subjects change in the TagDirectory
         a subject that a connection holds, and its tags changed:
           adapter.ChannelsOf(claims) gives the channels to subscribe to; the difference with the
           channels it subscribes to is made: subscribe to the new ones, stop the old ones,
           generation + 1, and the client is told (SubscribedFrame)
    2  adapter.Resolve(event)               the keys of the channels of the event
    3  adapter.Encode                       one block for each channel, once
    4  the block goes to the bounded queue of each connection that subscribes to the channel
  in the same queue and in the same order: a connection that comes or goes, a claim,
  a channel to subscribe to
        |
        v
gateway: one frame for each tick of each engine, made of the shared blocks, to the WebSocket
```

The dispatcher has one goroutine and one queue on purpose. What one engine emitted before it sent a message to another is seen before what the other emits after (see the TagDirectory), and a change of channels cuts the stream of an engine at one exact place.

| Audience | Channel | Built | Sent to |
|---|---|---|---|
| Everyone (world, zone or zonelayer) | the public channel of that scope | once for the whole scope | every connection that subscribes to the scope, the same bytes |
| In sight of some positions | the channel of each character whose sight reaches one of them (phase 3) | once, however many characters | the characters that see the position |
| Characters or players | a private channel of each recipient, in the engine that emitted | for each recipient | that recipient only |
| A group (a sect, later a sect inside a zone) | the channel of the group | once for the group | the members of the group |

One event may have several channels; a connection that subscribes to two of them gets it twice, and each event carries its number in the tick of its engine, so the client drops the copy. The audience kinds are a table, so a new kind of group is a new entry and the code that routes and sends does not change (R0).

**How a connection syncs with an engine.** The client does not wait for a snapshot to start: it keeps what it gets, asks for a state, and applies what comes after the state.

1. The adapter says which channels the connection subscribes to. Delivery starts them at an exact place of the stream (the dispatcher does it, so the cut is exact) and tells the client `Subscribed(engine, generation)`.
2. From then on the client gets a frame for each tick of the engine (the beat makes sure there is one with no events). It keeps the frames and does not apply them yet.
3. For each engine that it has no state of, the client asks `StateRequest(engine, generation, min_tick)`, where `min_tick` is the tick of the first frame it got, minus one.
4. The gateway checks it: the generation is the current one; `min_tick` is not above the latest tick it has seen of the engine by more than N ticks (a config variable; nothing is held for long); one request for each engine and generation, a repeated one is ignored. It holds the request until the stable tick of the engine is at least `min_tick`, for at most a time, and answers a bounded number of requests in each period, so a crowd that enters together does not stop the server.
5. The state is made by the state itself: the adapter reads the tags of the connection, calls `View(tags)` of the published copy (a method of each state of the game, which returns a plain value of what a viewer with those tags may see, since only the state knows what it may show), and encodes it. The copy is immutable, so this runs off the goroutine of the engine. The response says its tick `T`, the tick of the copy it used (`T` may be above `min_tick`).
6. The client drops the frames it kept with a tick up to `T`, applies the others in order, and goes on with the live ones, dropping a live frame with a tick up to `T` as well: the copy may be published before the dispatcher has handled the events up to its tick, so the state may come before the frames of the ticks it already holds. The sync of an engine is over when the client has caught up with the live frames. It is a state of each engine and not a step of connecting: the other engines go on syncing, and what the client shows for an engine that is not done (nothing, or a loading state) is the client's own.

Why this loses no event: the frames that the connection did not get are those before its first frame, which have a tick below it; a state at the tick of the first frame minus one or later holds them, and every frame from the first one up is kept. A tick that jumps in the frames of an engine means a frame was lost, and the client syncs again from the start. The order of the engine's publish and emit does not matter to this; the wait of the gateway makes it true when they are asynchronous.

**A new generation.** When a channel is added to an engine that is synced, or one is taken away, the client needs a new state: every event is a change of the state of its engine (R9), so a channel that has content (the members of a sect) holds events that apply to data that the client's state does not have, and the system cannot know that a channel is empty. A new generation says so: the client asks again, and a request of an old generation is refused. A new channel of a state that is small may later get a smaller state of its own (phase 3).

**A connection that comes, goes or is replaced.** The adapter manages no connection; the gateway closes and attaches, and the hub tells the game what was released (`ClaimObserver`, on the goroutine of the hub, where the directory is), so no other goroutine reads it. The game decides what it means. (Decided 2026-11-29: the plan first had the gateway tell the adapter.)

```
Hello --> gateway: login (service/auth: a guest or a token, and it gives the player)
gateway --"what does this connection hold?"--> adapter --> its claims (player, character)
gateway --> hub.Takeover(connection, claims), in one step on the goroutine of the hub:
     1  a claim that an older connection holds is taken from it, and that connection is
        closed (ErrReplaced; the gateway closes the socket with 4006)
     2  hub --"released"--> game, for the claims that the older connection still held and
        that the new one did not take; for the ones it took, the game is told nothing
     3  the new connection subscribes to what its claims say
gateway --"attached"--> adapter --> what an arrival is to the game
a connection that closes: hub --"released"--> game
```

**When the claims are taken (decided 2026-11-29).** When the connection has logged in, before the character enters (`EnterWorld` then; `CreateCharacter` and `JoinWorld` since 2026-12-05, [accounts](accounts.md)): the gateway never reads the game, so entering is a command like the others, which the adapter takes; the connection holds its player and its character before the character stands in the world, and the game makes it subscribe when its events come.

**Why the claims are taken and not released and attached again (decided 2026-11-29).** A connection that comes back with its token while the older one has not been seen to die holds the same player and the same character. If the older one were closed first, the game would be told that the claims were released and would send the removal of the character; the new connection would then make the character again, and the removal, which was already sent to another engine, could come after and take it out while it enters. Taking the claims in one step leaves the character where it is: the game is told nothing of the claims that the new connection holds all the time, and entering the world with a character that already stands there makes no new one.

The close of a connection that was already replaced is ignored, so the adapter is not told twice. An arrival does not always mean the character shows at once: the adapter decides.

**TagDirectory.** A table in memory, kept by the adapter: for each character, its tags. It is derived, never saved: the truth is in the states (R12), and the table is built again at each start.

- **At the start,** after `Recover` and `Handover` the cluster exists and has not run, and each engine that ran has published its state. The adapter reads the published copies of the zonelayers and fills the table, and only then `Cluster.Run` starts. No event can come between, so none is kept or compared by tick. The replay of a recovery emits nothing.
- **After that,** `ApplyEvent` keeps it: `CharacterEntered` sets the layer and the zone of a character (the event carries both, so no copy has to be read, even for a zonelayer that was just made), `CharacterLeft` clears the layer, and the last `CharacterEntered` wins. When a character takes an exit, the zonelayer it leaves emits `CharacterLeft` before it sends the message to the other zonelayer, so the single queue gives the table the `Left` before the `Entered`; if the other zonelayer cannot take it and puts it back, the `Entered` of the first one comes after, and the table is right.
- **A row goes** when an event says that the subject left the state for good. A death is not that: the entity stays in the zonelayer with no health until something removes it (today only a character and an item have an event for it).
- **Needs of the simulation (each is the owner's, R5):** `CharacterLeft` carries the `CharacterID` (it keeps the `EntityID`, which the client needs to remove the body); `CharacterEntered` carries the `ZoneID`; a `Character` has a `PlayerID`, 0 when no person plays it. The type `Tags` is the game's, next to `Audience` in `server/game/sim/state`.
- **A subject that a connection holds** whose tags changed makes its channels change; the others change only the row.

**What the game defines.** The type `Tags`; for each state, `View(tags)`; and in the adapter, `ApplyEvent` (events to changes of tags), `ChannelsOf` (claims to channels), `ApplyEngineRetirement` (what to forget of an engine that ended), `Resolve` (an event to the keys of its channels, from its `Audience()`), `Encode` (an event and a view to bytes), what a claim is, and what attaching and releasing do in the game. Everything else is the platform's.

**What is a warning, and what is not.** An abnormal case is logged as a warning, once for each period, and the system goes on; nothing is dropped or refused because of it. The queue from the engines to the dispatcher is a list with no limit (`channels.Unbounded`): an engine never waits to send to it, and it logs a warning when it is longer than a threshold. The same for a request that waited long for the stable tick, and a stable tick that is behind by more than N. What is bounded is what a client sends (the commands, the requests for a state, the size of a frame) and the queue of each connection: when it is full the connection is closed (4003); when a connection has not finished syncing an engine in a time, it is closed (4007).

**A character that has a player and no connection (game logic; designed in [accounts](accounts.md), agreed 2026-12-05).** It must not stand in a zonelayer. The owner designs for it an engine that holds hidden characters, as an archive: it does almost nothing, so it ticks at a wider period. Hiding is a command that sends the character to it, and showing brings it back to the place where it left, or another zonelayer, or at last the sect (forced). The adapter, not the platform, sends the commands: when a connection is released, when a character with a player appears with no connection (it is seen by `ApplyEvent`, and by the read at the start), and on a graceful stop, for every character with a player. Its design is agreed in [accounts](accounts.md): a guest's character is hidden, a temporary account's character is removed, and a character comes back to its place or to the spawn. Until it is built, in phase 2, the same rule is kept with a different command: an action makes the character of a guest leave the world when its connection is released, and at the start of the server the adapter sends it for every character that has a player (the same read that fills the TagDirectory); when the engine exists, the command changes from leaving to hiding and the rule stays.

**How a character gets its ID (decided and built in the world, 2026-11-29; changed 2026-12-05: `WorldPlayerCharacterCreateCommand` makes the character into the hidden engine and tells `PlayerCharacterCreated`, `WorldPlayerJoinCommand` brings it in, and the client never makes a character alone, [accounts](accounts.md)).** The world gives it: `WorldPlayerJoinCommand` and its action give a player the next ID of a character, or the one it has (so a client that enters twice has one character), send the character to the first zone, and tell the player with `PlayerJoined` (its answer to `EnterWorld`); `WorldCharacterForgetAction` tells the adapter with `PlayerLeft` when the character is gone for good. The adapter (built, 2026-11-29) holds only the claim of the player: the directory keeps `player → character` from these two events, the channels of a connection come from the character of its player, and there is no claim of a character. When `PlayerJoined` comes for a player that no connection holds, the connection is gone and the character is taken out at once (the adapter asks the hub who holds the claim). The gateway's game (`gatewaygame`) reads a `ClientMessage` and gives the command of the character that the directory says the player plays; the world, the zone and the zonelayer are found from the directory and the tags.

Built (2026-11-29): `ZoneLayerCharactersRemoveCommand{CharacterIDs}` and its action take the characters that stand in the zonelayer out of the world, and tell the world to forget their items (`WorldCharacterForgetAction`); one command can carry many characters, so the start of the server gives one to each zonelayer. `CharacterLeft` says in `LeftTheWorld` whether the character is out of the world or on its way to another zonelayer. `GuestCharacterRemover` (the adapter) asks for the characters of a connection that held a player when it is released; a character that no zonelayer holds then (on its way) stays in a set and is asked of the zonelayer it enters, until `CharacterLeft` says that it left the world. A zonelayer that does not take the command is a warning, and the start of the server is the net.

Built (2026-12-05): the hidden engine ([accounts](accounts.md), [hidden actions](../../docs/action/hidden.md)). The world asks for it (`WorldHiddenAddAction`); `ZoneLayerCharacterHideAction` sends a character to it, and `HiddenCharacterShowAction` brings it back to its place, or to the spawn of the first zone, with the real time that passed taken off its times (`Character.Elapse`). `GuestCharacterRemover` became `ReleasedCharacterSender`: by the kind of the account, a guest's character is hidden and the others are removed, and a hidden character is shown when its player is held again; the start of the server is `settleWhoWasPlayed`.

### Sight: what a client holds, and what it is told (phase 3)

Status: agreed (owner, 2026-11-29, and 2026-12-01 for the sight of each character and the visibility of each type of entity); built, except what is marked not built. The reference is [sight](../../docs/sight.md).

**The problem.** A client holds a state and applies events to it. With sight, something comes into what the client sees with no base to apply events to: another character walks into view (its events name an entity that the client does not know), or the viewer walks to a place where something stands still (no event is ever emitted for it).

**The rule.** An event is sent only to a viewer that holds the base it applies to. The base of a viewer is the state of each channel it subscribes to.

- **A channel is a character:** an event for whoever sees something goes to the channel of each character whose sight reaches the position of what the event is about, and a connection does not subscribe again when its character walks. A channel for a cell is not built: it told a client of the squares of the cells that its sight touched, so a character that was blinded to 5 tiles still saw 7, and a viewer could not be told exactly what it saw. The channel of a group is built for a group that shares its sight: a character is in one group at most, which the world keeps (`ShareSight`, true when the group is made) and gives to the character when it is made (the client sends the number of the group in `CreateCharacter`); what a group sees is what any character of it sees, each by its own sight and no more, so what a character sees because of the group is not shared again. An event of what the group sees goes to its channel once, and a character that is in no group, or in one that does not share, has the channel of its own. The cost is in the bytes of each connection, which grow with the size of the group up to what the whole map costs ([sight](../../docs/benchmark/sight.md)). A character in more than one group is supported by the client, which drops an event that comes twice; the game does not make one yet.
- **The sight is the character's,** in units, from the config (`player.stats.sight_units`, a screen of the client before it is zoomed), at most 8,192 units, and can be changed while the game runs (`SetCharacterStats`, with the other stats). A character sees an entity when the position of the entity is within the sight of its body, a circle; the size of the entity does not count.
- **What is known of a character depends on who asks.** Everyone who sees its body knows its public stats (most health, most energy, radius, visibility), its health and its energy; the other characters of its group know also the stats that the group shares (`Group.ShareStats`, and the sight when the group shares its sight) and its progress, in sight or not; the character knows all of it. Each kind has its own event and audience (`CharacterPublicChanged`, `CharacterGroupChanged`, `CharacterOwnChanged`), named by who is told and not by what they hold, since what they hold may change.
- **Visibility is the entity's:** a kind of entity, or a type of static entity (`visibility` of the entities file), is seen by all or only in sight. What everyone sees is in every view and its events go to the public channel; a boss or a pillar of a sect is `all`, a tree is `all` because the client finds its way and predicts its collision with the static entities of the whole zonelayer.
- **A state is asked for once,** when a connection subscribes to an engine. What comes into sight or goes out of it after is told by events, worked out from the positions before and after of each move, with nothing kept of what each viewer was told: an entity that comes into sight is told whole (`EntityEnteredSight`), one that leaves is told gone (`EntityLeftSight`). A body that goes in and out of the circle in one tick is not told, and one that stands on the edge comes and goes again and again.
- **When an entity in sight moves,** the zonelayer emits after the `EntityMoved`, to the characters for whom the position before and the position after are not on the same side of their sight, `EntityLeftSight` and `EntityEnteredSight`; a body does the same for what its own sight reaches, and so does a change of sight. The grid of the zonelayer (256 units; each entity in the cell of its position, each character in the cell of its body) finds the ones that may change, and a cell that lies wholly inside or outside the circles is taken or left without a test of each point. Who sees an entity that moved is a list that the directory keeps from these events.
- **Events carry absolute values** (the position it is at, the health now), so an event that is applied twice gives the same result.

**Levels of detail (not built).** An audience says the channels it goes to (a union), the tags it requires (an intersection) and the tags it excludes (a negative): the hub takes the connections of the channels, keeps those whose tags match, and builds one block for each (channel, required tags, excluded tags). There is no channel for a negative. One fact that groups see in different detail is a layer of events: the coarse one for everyone who sees it, and one for each group with the detail, written in separate fields of the entity of the client (a higher layer contains a lower one, so the client reads the finest it has). The exclusion is for what a group must not receive at all (a disguise). A tag that changes always makes a new generation, even when the channels do not change, because `View(tags)` changed.

**Test.** The events that a viewer is sent, applied to its `View(tags)` at tick T, give its `View(tags)` at tick T+k: the clients of the protocol on the real cluster and hub (`sight_test.go` of `protobufencoder`) and of the client against the real server (`test/integration/sight.test.ts`) for the whole way.

| Not chosen | Why |
|---|---|
| A set of the entities it knows, for each viewer | state for each connection, and the blocks are not shared |
| The client asks for each entity by ID | it cannot ask for what it does not know (a thing that stands still), it adds a round trip, a client can ask for every ID, and the answer tells whether an ID exists |

### AI for NPCs and monsters

| Choice | Options | What it changes |
|---|---|---|
| Decision model | State machine (FSM); behavior tree; utility scoring; GOAP; a mix | How much a designer can add without code, and how complex a monster can be |
| Where the AI runs | Inside the zonelayer engine as a scheduled action that produces actions; or an engine of its own that sends commands by message | Tick cost per layer (R12, the 45 ms budget), and whether the AI reads a state that is a few ticks old |
| What the AI may do | Only the actions a player's command makes (R0); or extra NPC-only actions | Fairness, and whether a client can show an NPC exactly like a player |
| Perception | Which events an NPC receives (all of its zonelayer, or only what it sees), sight and hearing range, memory of what it saw | Depends on the audience of events and on sight (phase 3) |
| Aggro and threat | One target; or a threat table; how threat is gained, lost and shared; leash distance and reset rules | How kiting, tanking and pulling behave |
| Thinking rate | Every tick; every N ticks; N depending on distance from players | CPU for 2,000 players and many NPCs |
| Sleeping | Whether and when an NPC with no player nearby stops thinking or stops existing | CPU, and what a returning player finds |
| Movement | Straight to the target; grid A*; navmesh; flow field; steering against crowding | Cost, and how sub-tile movement and walls are used |
| Spawning | Spawn points, respawn time, a limit of NPCs per layer; which scope owns the spawn state (zone or zonelayer); what happens when a layer is empty | R12 ownership, and the number of entities per layer |
| Group behavior | Packs, summons, bosses with phases, scripted events | Whether the AI of one NPC may read or command another |
| Data or code | NPC behavior described in data files and reloaded while running; or written in code | Who can change a monster, and how it is tested |
| Randomness and replay | All AI randomness from the seeded RNG of the engine, so a replay reproduces it without logging decisions | Replay and the hash (R9) |
| Lag and fairness | How far an NPC attack waits for the client's own timing (R8) | How fights feel at high latency |
| Debugging | A way to see why an NPC did what it did (state, scores, target) | Tools (phase 8) |

### The map of a zone and the checkpoint (for later, near the phase of the replay of the cluster)

**Decided:** the first way below. `Encode` of a zone writes its map, `DecodeState(r, version)` is like every other, the map goes with every checkpoint of the zone and with the record that begins its log, and there is no `tilesOf` and no zones held by a builder (there is no builder). The size for each checkpoint is accepted; the owner raises the checkpoint period when it matters. The other ways are for when it does.

| Way | What it is | Gives | Costs |
|---|---|---|---|
| Write the map in the checkpoint | `Encode` writes the map, `DecodeState(r, version)` is like every other | no `tilesOf`, no zones held by the builder, and the map goes with the checkpoint | the size of the map for each checkpoint of each zone: about 60 a hour, so 7.5 MB an hour for a map of 1,000 by 1,000 tiles before any compression; fine for a small map |
| Write the map in compressed runs | the same, with the blocked tiles as runs | most of the cost of the first way is gone | a codec of runs for the bitset |
| Separate static data from the state | the map is not a field of the state: the engine holds it, as it holds the configuration, and an action reads it through the context | the right model; every state is read by `DecodeState(r, version)` | the platform has to carry data of the game; `NewState` and every action that reads `TileMap()` change |
| A reference in the log (the way the owner proposed) | a format for reading by reference, `KindRef`: a file name and the number of a record in it; the reader opens that file at that record and takes out a record of its own kind and body, as usual | generic: any big body (a map, a message sent many times, a copy that many engines read) is written once; the log and the checkpoint stay small | a record can be reached by its number (an index of `segmentlog`, which is read in order today); the target is written and committed before the reference; a reference to a reference is refused or its depth is limited; what is referenced is never deleted; `Body.Same` compares what a reference gives |

- **Where a reference is read:** the checkpoint is not a record of the log, so the format has to be under both: `binary.Writer.Ref(file, n)` and a `binary.Reader` that is given a function that resolves a reference. Then `DecodeState(r, version)` keeps one signature, and what loads the map is the reader, not the decoder of the zone.
- **Not decided:** who writes the map once and gives its address (file and record) to the state at `Encode`; this needs a place where the cluster registers its assets when it starts.
- **Decision:** not made. The size of the real maps decides between the first ways and the last two.
