# Phases

Every phase has tasks and a measurable acceptance. There are no weeks: a phase starts when the one before it has passed acceptance. Every design marked `(pending approval)` needs the owner's approval before any code is written; state methods and actions are the owner's (R5). Running phases in parallel is up to the owner, who opens separate sessions and branches; the plan only states the dependencies.

The performance targets are the minimum for every phase: 2,000 players at once on one machine (one machine is one world), p99 of a tick under 20 ms at the network layer and under 45 ms per layer.

**Stage: pre-alpha.** There is no official production yet, so any breaking change in the code (not only a data format) is made as it is and everything that depends on it is refactored, with no version and no back-compatibility ([R15](../rule/r15-versioned-data-formats.md)). It lasts until the owner says it is over and changes this line; from then on R15 applies in full.

**The platform first.** Everything of the game of cultivation (the numbers and rules of combat, death, level and experience, seasons, offline cultivation, quests, economy, sects, war) comes after `base-v1`, in phase 10; the phases before it build a generic platform that any game that runs in ticks can use, and what they hold of the game is a sample (R2). When a task of a phase before `base-v1` turns out to be the game's own, it moves to phase 10.

**To decide what to do next, read this file and [roadmap.md](roadmap.md) together, both every time:** the phases say what the whole plan holds and how far each phase is, and the roadmap says what is built and what is next, in order.

## Progress

Every phase records its progress directly under its heading, in a `**Progress:**` line with one of three values: `not started`, `in progress` or `done`. A short note after the value says what is already built and what is missing. The line is updated in the same PR that lands a task of the phase, and a phase becomes `done` only when its acceptance has passed.

## Order and dependencies

```
0 Foundation: entities and items
  1 Durable engine: checkpoint and event log
    2 Early playable slice (first client: fight, pick up, drop, monsters)
      ├─ 3 Space ── 4 Characters and combat ── 5 Effects
      ├─ 6 Storage
      ├─ 7 Network and accounts (complete)
      └─ 8 Client and tools (complete)
            9 Content before base-v1 ── tag base-v1
                                          10 Game business
```

After phase 2, the branches 3 to 5, 6, 7 and 8 do not depend on one another beyond the interfaces already fixed; phase 9 needs all of them.

---

## Phase 0: Foundation: entities and items

**Progress:** done.

Clean up what is unfinished and lay the foundation for entities before building further.

- Update `README.md`, `docs/action/*.md`, `docs/entity/*.md` and the rules (R3, R2 and the opening of `plan/rule/index.md`) to match the scope of the plan.
- **An entity is an interface** (detail pending approval): `ID()`, `KindID()`, `Position()`, `Radius()`, `BoundingBox()` (the smallest rectangle that contains the entity, derived from the position and the radius, for the grid). Collision uses the radius. Every entity is a value type (R13); a change replaces the value in its container.
- `CharacterEntity` and `ItemEntity` (a dropped item, removed when its lifetime ends), and `ExitEntity` (an exit that the world puts in a zone while the game runs, which every zonelayer of the zone reads from the published zone). The body of a character is moved to this interface.
- A pickup action: the picker must be within a given radius and chooses the exact `EntityID` of the item (the client works out which). The item is removed from the zonelayer and added to the inventory of the character in the same action, since the inventory is in the `Character` of the zonelayer ([items](items.md)); what does not fit stays on the ground. (agreed)
- Events: item appeared, item disappeared (with an ID registered in `events.go`).
- An R13 test for every state: changing the state after `Clone` does not change the copy.
- Rules R12 (one engine owns a piece of data) and R13 (value or `Clone`) are written; keep them in step with `plan/rule/index.md`.
- Business examples in the code (item, monster, sample stats) are only examples, to expose a design that does not fit early; a base game changes them later.

**Acceptance:** `make ci` passes; the documents match the code; pickup tests (inside and outside the radius, an item already taken, an item removed at the end of its lifetime, two players at once and only one gets it); the R13 test; the owner has confirmed every "pending approval" point of this phase.

## Phase 1: Durable engine: checkpoint and event log

**Progress:** done. Built: the event log in files for each engine (the records of every kind, a codec for every action, command and message, the dependencies between engines, the repair after a crash); the replay of a whole cluster from tick 0 and from checkpoints, with the recovery line, its cache, the cut and the archive; the checkpoint of an engine with what it waits for, taken by each engine at an offset of its own and written by one writer; going live from a recovery (`Result.Handover`); the messages that an engine holds until their receivers say they are safe; engines made and ended while the game runs, by requests (the coordinator engine, the orchestrator and the directive router), so zonelayers are added and removed while running; the read of another engine by a read-only interface; a stop that loses no message (`Run` ends where it is, and a message that waits in a channel is held by its sender until it is acked and sent again after a restart); a refused or lost message logged where it happens, and the time of the ticks of each engine logged as a summary; the benchmarks on one and two cores, of many zonelayers in parallel and of every action and state method. The replay in parallel is a later optimization (see [roadmap.md](roadmap.md)); the log and the checkpoint of the cluster are as built (the design in [proposed-designs.md](proposed-designs.md) matches the code, with no manifest and no control stream).

- **The event log is written to a file, append-only** (like Kafka): divided into segments, indexed by `Step`; not pushed to S3 yet. The format is agreed, see [proposed-designs.md](proposed-designs.md). Built: [eventlog](../../docs/eventlog.md).
- **Benchmarks on a fixed number of cores (built: [cores](../../docs/benchmark/cores.md)), done early in this phase, before the checkpoint:** the server will run on a machine with one or two cores, the simulation included, so the benchmarks of the engine, the simulation and the event log are run with the cores limited to 1 and to 2 (`GOMAXPROCS` and `taskset`) and not left to use all of them. The results in `docs/benchmark/` get a column or a table for each, and the many engines of `FileTickManyEngines` are measured paced, as an engine ticks, with the p99 and the worst tick, besides the saturated run.
- **Periodic checkpoint:** write the whole state of some engines so that a replay does not have to start from the beginning. The period is a config parameter, much rarer than the hash. Engines do not write at the same time: each engine has its own offset (the hash of its ID, as the sparse hash has) to avoid CPU peaks. Writing happens after the tick ends (R12). (agreed) Built: [checkpoint](../../docs/checkpoint.md).
- **The checkpoint holds what the engine is waiting for, and not only the state:** the scheduler (what is set for a tick, the next one included, which includes what sets itself again). Without them a restore loses every action that waits (a shield, a run of movement, the removal of an item), and the state alone shows no sign of it. Each action has a codec, found by its ID in a table (R0) with a test that fails when an action has none; the hash covers the scheduler too, so a restore that differs is found by the replay. (agreed)
- **Every place that puts an item on the ground goes through `ZoneLayerItemEntityAddAction`,** the only place that sets the removal of an item, because a state method cannot schedule anything. (agreed)
- **The log and the checkpoint belong to the cluster (agreed and built; the design is in [proposed-designs.md](proposed-designs.md)):** each engine writes its own files and stays independent, and the files are one log of the cluster with a manifest. Each engine takes its own checkpoints, with no set for the cluster. Loading is the replay: no engine loads or replays alone.
- The replay runner reads the whole log, runs every engine again in an order that respects what depends on what (messages, copies read, messages that came back, engines added or removed; there is no global tick) and compares the hash at each recorded point. It starts from tick 0 or from the checkpoints of the engines. It runs the real engines with replay adapters in place of the router, the store, the emitter and the log. Going live after a restart makes the engines again in the real environment, each from a checkpoint taken of the replayed engine at its last tick, so no engine that runs carries an adapter of the replay.
- **Replay in parallel, as live does:** after the runner that plays the engines in turn, one goroutine for each engine, each waiting for the messages, copies and returned messages it depends on, so a replay uses the cores the cluster uses. (a later optimization)
- **Nothing of the log or the checkpoints is deleted:** deleting, archiving and storage of old segments and snapshots are a separate job, planned later.
- Add and remove zonelayers while running. Built: by requests ([engines](../../docs/engine_lifecycle.md)). A zone that makes a layer when someone arrives, and a change of layer within the zone, are the rule of the game that says when and for whom: they are after `base-v1` (phase 10).
- **A read of another engine returns a read-only interface (built):** `Registry.Get[T](id)` finds the state that the engine with the ID published and returns it as a `T`; the game asks for `ReadOnlyWorldState`, `ReadOnlyZoneState` or `ReadOnlyZoneLayerState` (the read methods of each state, none that changes it), not the state itself. An action then cannot change a state it does not own by mistake (R5, R12), and the compiler checks it instead of a review. The read-only interface of a state is declared with it. An ID that was published by no engine, or by one whose state is not a `T`, is an error, not a nil.
- Graceful stop (built, [engine lifecycle](../../docs/engine_lifecycle.md)): `Run` ends where it is, writes nothing and sends nothing back; a message that waits in a channel is held by its sender until it is acked, and the senders send it again after a restart, so a kill and a stop lose no message that was received.
- Queues with no limit (built, [logged problems](../../docs/logged_problems.md#queues-with-no-limit)): between the engines, for the log, the checkpoints and the event log nothing is refused or dropped for a full queue (`channels.Unbounded`), and a queue that is long is a warning in the log. The commands that the clients send are the one queue that is bounded.
- Plain engine metrics (built, [logged problems](../../docs/logged_problems.md#time-of-the-ticks)): the time of the ticks, as a summary in the log; the engine does not know Prometheus. The players and the capacity are of the game and come with it.
- A test that `Step` and `Run` give the same result for the same input (built: `TestEnginesThatRanOnTheirGoroutinesAndStoppedAreWhereStepsPutThemAtTheSameTick`).
- A baseline benchmark for one full zonelayer and for many zonelayers in parallel.
- **A benchmark for every mechanism and action that is built, recorded in `docs/benchmark/`** (a file for each group, always the latest numbers; the path of a move is the first, in `docs/benchmark/move.md`): the plan and the scheduler, each action, the state methods, the hash and the clone of each state, an engine tick with and without a crowd, the router and the event log.

- Cooldowns that follow a character from one engine to another are after `base-v1`, in phase 10 (they are the game's).

**Acceptance:** a replay of the whole cluster from a checkpoint matches the hash, with actions waiting in the scheduler at the moment of the checkpoint (an item with an expiry, a shield, a run of movement that waits its turn); the checkpoints of the engines do not fall on the same tick (CPU peak measured); the metrics and benchmarks are recorded; a kill and a graceful stop do not lose a message that was received.

## Phase 2: Early playable slice

**Progress:** in progress. Built: the delivery of events of the platform (`platform/runtime/delivery`: the dispatcher, the channels and blocks, the claims, the channels that start at an exact cut, the generations, the requests for a state, the warnings; [docs/delivery.md](../../docs/delivery.md)), `Emit` at every tick, a `PlayerID` of a character, and the zone and the character in the events of a character that comes and goes. `View(tags)` of the three states, and the adapter of the game (`server/adapters/deliverygame`: the directory of the characters, the channels of a connection from its claims, the channels of an event). The protocol (`proto/`: the transport and game files with buf, `make proto`, the writer of the frames of a tick in `server/gateway/frames`, and the encoder of the game `protobufencoder`; [docs/protocol.md](../../docs/protocol.md)). The removal of the characters of guests (an action and a command for the zonelayer, `LeftTheWorld` in `CharacterLeft`, `ClaimObserver` of the hub, `GuestCharacterRemover` of the adapter, [docs/delivery.md](../../docs/delivery.md)). `Hub.Takeover` (a newer connection takes the claims of an older one, which is closed with `ErrReplaced`; the game is told nothing of the claims that were taken) and the `seq` of a command in the frame of the transport (`GameCommand`). The gateway (`server/gateway`: the WebSocket with `gws`, the login, the limits, the clocks of the sync and of the heartbeat, the close codes; `server/service/auth` with its store in memory; [docs/gateway.md](../../docs/gateway.md)). The world gives a player its character (`WorldPlayerCharacterCreateCommand`, `WorldPlayerJoinCommand`, `PlayerCharacterCreated`, `PlayerLeft`; [docs/action/world.md](../../docs/action/world.md)). The adapter of the game for the gateway (`server/adapters/gatewaygame`: a message of a client into a command of the simulation for the character of its player; the connection holds the claim of the player alone, and the directory keeps who plays whom from the events of the world), with a test that goes from a login to a character that walks and is seen. The server (`server/cmd/game`: the flags, a new cluster with the world file or a cluster made again from its logs, the characters of the last run taken out, the order of the stop; `server/game/worldfile`; [docs/server.md](../../docs/server.md)); `cmd/world`, the script that showed the flow, is gone. Left: the drop and the pick-up of the sample slice, and what the client shows of them. The design is in [proposed-designs.md](proposed-designs.md#early-playable-slice-phase-2); the choices that are not marked (agreed) wait for the work to reach them. The monsters, the drop and the fight of this phase are sample content (R2): the game of cultivation comes after `base-v1`.

Goal: a client that works from end to end (client to server and back to client) with the basic functions, so that the later phases can run in parallel with the frontend.

- **Protocol:** protobuf with `buf`, binary frames over WebSocket, events batched per tick, generated code for Go (built) and TypeScript (with the client). (agreed; [protocol.md](protocol.md))
- **Gateway:** WebSocket; authentication once when the connection opens (password hashing with argon2id, session token), later messages are not authenticated again; heartbeat; a bounded send queue, slow clients are disconnected. (pending approval)
- **Delivery of events (platform):** `platform/runtime/delivery`, with no network and no game: a dispatcher that gets the events of every engine at every tick, channels and blocks built once, the claims of the connections, the channels of a connection that start at an exact cut, the sync of a client with each engine by a state that it asks for, and warnings in the log for what is abnormal. (agreed; the design is in [decisions.md](decisions.md#how-events-reach-clients))
- **Adapter of the game:** the TagDirectory, the channels of a connection from its tags, the `View(tags)` of the states, the commands that a connection that comes or goes sends into the game; no leak is tested. (agreed)
- **In-memory store** (accounts, characters) behind a port defined by the caller (R1); sqlite3 takes its place ([accounts](accounts.md)) without changing the simulation.
- **Functions:** enter the world, walk, fight (normal attack), monsters (NPCs with a minimal AI), a drop when a monster dies, pick up an item, chat.
- **Web client:** TypeScript, PixiJS and Vite; it only needs to draw the map, entities, health bars, a minimal inventory and chat. The owner does not review the frontend, so the tools are chosen to be fast and stable, and the code is kept small.
- A Go bot that uses the same protocol to test. (built: `tools/loadbench`, whose players log in, walk and chat; [load](../../docs/benchmark/load.md))

**Acceptance:** a real player enters from a browser, walks, fights a monster, sees the drop and picks it up; the load of crowds is measured by `tools/loadbench` ([load](../../docs/benchmark/load.md)), with no fixed number of players; a client that does not read is disconnected while the server keeps running; a packet test shows no information leaks.

## Phase 3: Space

**Progress:** in progress. Built: sight ([sight](../../docs/sight.md): the sight of each character as a circle, by the position of what it sees; the events of what comes into sight and leaves it; the view of a viewer; the visibility of each type of entity; and the client that merges a state), and the grid of the entities and of the characters of a zonelayer (`shared/spatialgrid`; [docs/entity/entity.md](../../docs/entity/entity.md#the-grid-of-the-entities)). The load of the server under crowds is in [benchmark/load.md](../../docs/benchmark/load.md).

**Priority:** high; planned for the near future, before the later phases that depend on telling clients what changed. The choices behind it are in [decisions.md](decisions.md).

- **Grid (built, except the cells that changed):** a spatial index: each entity belongs to one or more cells of 256 units by its `BoundingBox`, and the zonelayer finds the entities in an area. Knowing which cells changed in the tick is built with sight, which is its only reader. (agreed)
- **Sight (built, except levels of detail and a state for each cell):** entering and leaving sight; who sees whom: the cell is the base of what a client holds, and a tag that changes makes a new generation ([decisions.md](decisions.md#sight-what-a-client-holds-and-what-it-is-told-phase-3)). An audience with required and excluded tags and the state for each cell that is gained are not built; a group of characters that share their sight is (one group for a character, kept by the world, with the channel of the group). (agreed, owner 2026-11-29 and 2026-12-01)
- **Monsters (built, the rabbit):** a character with a species, a spawner of a map that the world makes from the configuration and sends to the zonelayer (the world makes the monster and gives its ID and its group), auto mode (patrol, go after a target, hit it, go back; the ways that the server works out are the ones that the client works out), and a corpse for a while when it dies ([monster](../../docs/monster.md), [benchmark](../../docs/benchmark/monster.md)). Auto mode for people (normal, combat and aggressive, with a button on the client for combat) is built; skills other than the normal attack, and the loot, are not. (agreed, owner 2026-12-01)
- **Spawners and zonelayers made by the zone (agreed, owner 2026-12-02; three commits in one pull request, each passing `make ci`):** (1) one package `state/entity` for the entities of the zone and of the zonelayer, one table of decoders by kind; (2) a spawner is an entity of the zone, put there by `WorldZoneSpawnerAddCommand` from the world file (species, center, radius), and the zone sends it to every zonelayer it has, once, with `onfail.Retry`; the map keeps terrain, statics, exits and the spawn point only; (3) the zone creates its zonelayers (`ZoneZoneLayerCreateCommand`), and the announcement of a zonelayer to its zone is removed. (built)
- **Loading state:** a new entity stays hidden until it has loaded. (agreed, detail pending approval)
- **`observe`:** project events into observations per viewer; group by cell once and reuse; a no-leak test (see [proposed-designs.md](proposed-designs.md)). (pending approval)
- **Resolving audiences (high priority):** every event already declares who receives it (`Audience()`: everyone in the scope, a list of characters, a list of players, or whoever sees some positions). Phase 2 resolves the first three to channels; here whoever can see a position becomes the channels of the characters whose sight reaches it, and an NPC receives events like a player does and decides from them.
- **Delivery to clients (high priority):** the mechanism is built in phase 2 ([decisions.md](decisions.md#how-events-reach-clients)): an event goes to channels, and the block of a channel is built once and sent to every connection that subscribes to it. This phase adds the channels of the characters that see a position (an event is encoded once, and a block holds a reference to it for each viewer), the groups (a sect, a sect inside a zone), the states that are small for a cell that a connection gains, and the benchmark of a crowded layer.
- **One event or two (high priority):** when different viewers must see different things of the same fact, emit two events with two audiences ("you picked up 3 swords" private to the owner, "someone picked something up" for the area), so every response stays shared and a secret never reaches the wrong channel.
- **The cost of telling clients (high priority):** with N entities that move and V viewers in the same crowd, delivering each move to each viewer costs N times V every tick (22,500 deliveries for 150 and 150 in one layer). Building a response once per channel is the main saving; the other ways to reduce it (one move per entity per tick, a lower send rate for what is far, a cap of visible entities, known-sets of who sees whom) are listed in [decisions.md](decisions.md), with a benchmark of a crowded layer to choose by.
- **A body is blocked by other bodies, for some of them and not for others (agreed, detail pending approval):** a move already stops at tiles that cannot be stood on (the body is a square of its radius, of any size). Bodies of entities can stop each other as well, and not every body does. Each body says whether it blocks and which others block it, so that, for example, some bosses cannot be walked through while players walk through each other (and through monsters that do not block). The rule is a table over the kinds and groups of body (R0), not a branch in the move; the lookup of the bodies in the way uses the grid, so it costs what is near the path and not the entities of the layer; and the move is benchmarked with a crowd (`docs/benchmark/move.md`). **Where each collision is computed:** terrain stays in `TileMap` (one bit for each tile; it never changes and every copy of the zone state shares it), and collision with other bodies, including things smaller than a tile, is computed in the zonelayer from the entities found through the grid, never in `TileMap`. A move is two steps: `TileMap.Reach` gives where terrain stops the body, then the bodies near that stretch of path can stop it earlier; sliding along a body is not planned. (pending approval)
- **Terrain (agreed, owner 2026-12-03; built):** the ground has kinds besides the walls, one bit array for each kind (a cell may be of several, and they add up), written in the map file as `terrain` rows and told to the clients. Each kind adds a number of units a second to the speed of whoever stands on it (a road: +20, `terrain.road.speed_delta_per_second`), for people and monsters alike, and the client works out the same step for its prediction. Swamp and other kinds are new entries, not new rules. See [tilemap](../../docs/tilemap.md#terrain).
- Read the map from a file (Tiled, or another format the owner picks): map, spawns, destinations, exits. (pending approval)
- More kinds of entity when needed: corpse, resource, portal, trap, projectile (see [proposed-designs.md](proposed-designs.md)). (pending approval)

**Acceptance:** tests for entering and leaving sight; the no-leak test; lookup by area is correct; a benchmark of 150 entities in one layer is recorded.

## Phase 4: Characters and core combat

**Progress:** not started

Only the mechanisms are built here; the numbers and rules of the game (formulas, death, level and experience, the regen) are in phase 10.

- Character stats and derived stats come from a data file; table-driven tests. The set of stats is decided by the data. (pending approval; built so far: each character has its own health, attack and defense, from the configuration of its species)
- Skills (normal attack is a skill) with the cooldown as a config parameter. (agreed, owner 2026-12-02; built: a skill is a value in the character, the small interface `Skill` in `state` and the kinds in `action` with their actions; a skill gives the action of each engine it touches (`ZoneLayerAction`) and a thin cast action adds it to the plan; cooldown kept in the skill and not in the character, read lazily from the configuration with a default and a log line; the damage is the attack times the scale less the defense)
- A design for hit resolution under network lag: how far the server trusts the client. (pending approval)

**Acceptance:** the stats come from a data file and the tests by table pass; a skill with a cooldown that is a config parameter works; the choice of how far the server trusts the client is made; the replay of a fight keeps the hash.

## Phase 5: Effects

**Progress:** not started

- The effect framework: the `Effect` interface, a registry by ID, standing actions by scope (the owner acts, the owner is acted on, around the owner, in the zone, on the whole server). (pending approval)
- Plan indexes by kind and target when a benchmark requires it (`FindByID` exists).
- 10 sample abilities covering all three scopes; an activated ability stays in the state until it expires. (pending approval)
- Ability secrecy: recognized through `observe`, with a no-leak test.
- **Performance gate:** one full layer of 150 entities and 4 layers in parallel, each entity with one effect ability, p99 of a tick under 45 ms per layer. If it is not met, stop and fix the effect design before building further. (agreed)

**Acceptance:** the performance gate is passed; the no-leak test through `observe` passes; every sample effect has a test and lives in one file.

## Phase 6: Storage

**Progress:** not started

- **The store** (sqlite3 now, one adapter; Postgres only when there are many players, [accounts](accounts.md)) holds the important data: accounts, characters, inventory, configuration, chat history, seasons. The schema is divided by account and by season; migrations (goose); generated queries (sqlc). (pending approval)
- The accounts are in sqlite3 from [accounts](accounts.md); the other data follow behind the same kind of port, without changing the simulation.
- A write-behind queue: save positions and characters without blocking a tick; always write after the tick ends (R12). (pending approval)
- Character names: normalization, alphabet, duplicate check, banned words. (pending approval)
- Push closed event log segments and checkpoints to S3, keeping the keys and hashes in the store. (low priority, last in this phase)
- What more than one process brings (the lock of the directory of an event log among it) is collected in [More than one process](roadmap.md#more-than-one-process); one process runs until then.
- Preventing duplicated items: an item has an ID of its own and exactly one owner (an entity on the ground, an inventory or a corpse); a transfer is one operation (R12); entity and item IDs are never reused. (pending approval)
- Cooldowns: saved as an instant of real time for each key and loaded as the ticks that are left, by the adapter between the store and the engines (see phase 1). (pending approval)
- `Character` already moves intact between layers: reuse it for saving and loading.

**Acceptance:** after a sudden stop and a restart, a character keeps its position and inventory (error at most one write period) and no item is duplicated; tests on a real sqlite3 with `-race`.

## Phase 7: Network and accounts (complete)

**Progress:** not started

The basics of the gateway and the protocol exist from phase 2; this phase completes them.

- The full protocol: error codes; text keys and parameters for localization ([i18n](i18n.md)); a protocol version. (pending approval)
- Gateway: a command rate limit, packets batched per tick, reconnection. (pending approval)
- Accounts: the temporary account and the guest are designed in [accounts](accounts.md) (agreed); registration, linking a password; one connection per account. (pending approval)
- Character creation; chat history.
- Configuration in the database, reloaded while running (a watcher), a whole set is rejected when one value is wrong.
- Adapters follow R1; `cmd/*` is the only place that connects the layers.

**Acceptance:** 2,000 bots log in, walk across many zones and chat; p99 of a tick under 20 ms; the packet no-leak test passes; the command rate limit tests pass.

## Phase 8: Client and tools (complete)

**Progress:** not started. The git hook that runs `make ci` before a commit exists (`make hooks` installs it).

- Web client (TypeScript, PixiJS): the image pipeline, pixel art and map tools, the remaining screens.
- Load bots for measurement scenarios.
- Deployment: docker compose, CI, a git hook that runs everything CI runs.
- Observability (low priority): metrics, pprof, a dashboard, non-blocking logs; done last when the rest is stable.

**Acceptance:** a real player can play the full version in a browser; it runs with docker compose.

## Phase 9: Content before `base-v1`

**Progress:** the tag `base-v1` was made on 2026-12-03, on the commit where the platform last changed (the owner decided it); what of this list is not built is built as content, after the tag

- Monsters with a full AI state machine, spawn areas, drop tables. The choices to make first are listed in [decisions.md](decisions.md). (pending approval)
- Items, inventory, equipment: the samples are designed in [items.md](items.md) (agreed, owner 2026-12-04).
- Basic quests. (pending approval)
- A semantic review (R2): code, names, config variables, and sample content marked as examples; then tag `base-v1`.

**Acceptance:** the semantic review passes; tag `base-v1`; a player can fight a monster, pick up items and take a quest.

## Phase 10: Game business (after `base-v1`)

**Progress:** begun: the stats of a character (health, physical and magic attack and defense, critical rate and damage, accuracy, dodge, speed, sight, radius, visibility, enlightenment, luck, and the most energy, which no rule spends yet), all of them changeable while it plays; its progress (spiritual qi, cultivation level, experience, level), which no rule raises yet; what is known of a character split in three, told by three events: everyone who sees it, the characters of its group, and itself ([skill](../../docs/skill.md)); only health, physical attack and physical defense, the speed, the sight, the radius and the visibility have a rule so far

The game's own business enters through the extension points of the base (R2): cultivation, quests and story, economy (a system market), sects, war and territory, large-scale abilities, seasons and closed testing, the languages after vi and en ([i18n](i18n.md)). Also what was moved here from the phases before `base-v1`: the attack and defense formulas (replacing the temporary damage `1`), dodge and critical hit; death, respawn, level and experience; the regen of the owner's design; seasons and offline cultivation computed once at login (a gameplay design); the zonelayer that a zone makes when someone arrives, and the change of layer within a zone. Each group will have a plan file of its own when its turn comes.

**Cooldowns follow a character from one engine to another and through the store (agreed, detail pending approval).** A cooldown is the first tick at which a character is free, in the clock of the engine it is in (`Cooldowns`). The engines tick at their own pace (`Cluster.Run`), so that number means nothing in another engine. Between engines (agreed, owner 2026-12-04; built: `Character.Leave` and `Arrive`, [character](../../docs/entity/character.md#equipment-and-modifiers)): the engines also differ in the length of a tick, so a character is carried with the milliseconds left of each cooldown (and of each modifier that ends by itself), worked out by the engine it leaves, and the action that takes it in turns them into its own ticks, rounded up, so the engines use nothing but ticks and a replay stays exact. Through the store a cooldown is an instant of real time (UTC) for each key, kept by the store and the adapter around it: when it saves, the instant is now plus the ticks still to go times the tick period; when it loads, the ticks still to go are the time left until that instant divided by the tick period, rounded up, and they go in the command. A cooldown keeps running while the character is offline, because the store keeps the instant; while a character is hidden, its cooldowns and modifiers run on in real time from the instant it was hidden ([accounts](accounts.md#6-time-runs-on-while-a-character-is-hidden), agreed 2026-12-05; built: `Character.Elapse`). Rounding up means a cooldown never ends early, and the error is at most one tick; a message through an exit adds the time it waits in the inbox of its receiver (one or two ticks). The event log records the keys and the numbers of a command as they are carried, so it does not depend on this. The saving and loading are in phases 6 and 7.
