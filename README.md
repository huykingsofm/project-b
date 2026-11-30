# project-b: an online game

project-b is built to cover everything an online game needs: the simulation engine, space, characters
and combat, effects, storage, network, accounts, a client, tools and content (the phases are in
[plan/en/phases.md](plan/en/phases.md)). What exists today is the simulation core, the delivery of
what it emits, a gateway that takes WebSockets, a login, and a server that wires them: a client that
speaks the protocol can log in as a guest, enter the world, walk, chat and see the others. It
builds and its tests pass; `go run ./server/cmd/game -dir <dir> -world test/world-test-small.json` runs the server ([docs/server.md](docs/server.md)).
There is no database yet. `client/` is a web client that shows what the server does today ([docs/client.md](docs/client.md)).
The offline prototype, its art, and the Thanh Khê export are indexed in [docs/clientdraft.md](docs/clientdraft.md).

```
make hooks   # once for each clone: runs make ci before every commit
make ci && go run ./server/cmd/game -dir /tmp/game -world test/world-test-small.json
```

The rules the code follows are in [plan/rule/index.md](plan/rule/index.md). How the simulation works, the actions and the entities are in [docs/simulation.md](docs/simulation.md).

## Layout

```
docs/
  action/                           reference of the actions: index.md (conventions, priorities, index), and world.md, zone.md, zonelayer.md
  coordinatorengine.md              the coordinator engine: the configuration it holds, how it is changed and read
  tilemap.md                        reference of TileMap: cells, construction, Free, FreeForBody, Step, occupancy
  config.md                         the configuration: variables with no default, the options Fixed and Public, how it is loaded and read
  world_file.md                     the world file: the configuration and the zones that a new cluster starts from
  shared.md                         the small libraries of `shared`: atomicfile, rand, bitset (the others have a document each)
  logged_problems.md                what is logged when something is not as expected: refused and lost messages, the time of the ticks
  simulation.md                     how the simulation works: platform and game, states, a tick, delivery, replay
  entity/                           reference of the entities: entity.md (the interfaces), character.md, item.md, exit.md
plan/
  rule/                             the rules (index.md)
shared/                             libraries of our own, each a package; import nothing of the project
  stablemap/                        Map: index + keys + vals, stable order of visit
  table/                            Table: a stablemap with columns of one or two keys (Index, Lookup); PriorityQueue: elements taken by priority, with the same columns
  ring/                             Ring: the last rows of a log that only grows (the chat)
  registry/                         Registry: the latest published copy under a key
  codec/                            Registry: kinds told apart by a number, each with the function that reads it
platform/                           what any game that runs in ticks is made of; imports nothing of the game
  config/                           Var[T] with limits and flags, values parsed from JSON text, an immutable Snapshot; configtest/ for tests
  sim/                              State, Action[S], Command[S], Message, Plan, Scheduler, ActionRegistry, Codecs, and the state of the coordinator engine
    onfail/                         the kinds of OnFail (retry, redirect, compensate, notify, escalate, drop)
  runtime/                          what runs the engines
    engine/                         Engine[S] that runs any state, its peer, the environment, the registry that makes engines
    router/                         the router of the messages, the channels, the router of the directives
    stable/                         the store of the states that the engines publish and read, and the board of acks
    cluster/                        the cluster of the engines, its orchestrator, and stepping (the code that steps it)
    testkit/                        toy states and actions, to try the mechanisms with no game
  journal/                          what is written to play the cluster again, and the playing
    eventlog/                       the event log of an engine, in memory and in files; where each engine's directory is
    checkpoint/                     the checkpoint files of an engine, and the writer of them
    replay/                         plays a cluster again from the event logs and the checkpoints: the recovery line (the plan), the cut, the run
server/
  cmd/game/                         the server: the flags, the wiring of every piece, and the stop
  adapters/                         what a layer needs of another, one package for each pair (deliverygame, gatewaygame, ...)
  gateway/                          the WebSocket, the login, the limits, the frames of a tick
  service/auth/                     who a connection is: a guest, a token, a player
  game/                             this game: the states, actions and commands
    worldfile/                      the world file: the configuration and the zones that a new cluster starts from
    sim/
      state/                        IDs of what lives in the states, Entity and the kinds, Vec (units), Rect, Facing, Audience
        world/ zone/ zonelayer/     the state of each scope, and below each an entity/ and an event/ package of its own
      action/                       every action (<scope>_<words, general to specific>_action.go), the registers, the priorities
      command/                      what comes from outside; translates into actions
      tilemap/                      the map of a zone: cells, walls, spawn, the occupancy of the static entities, and the exits (the zone state holds it and makes entities of them)
    testkit/                        the world, the scenario and the recorder that the tests of the game share
```

The rules the code follows are in [plan/rule/index.md](plan/rule/index.md). How the simulation works, the actions and the entities are in [docs/simulation.md](docs/simulation.md).

## Not built yet

Spatial grid and sight, observers that project per viewer, the store, monsters, drops, quests, sects.
State methods and actions beyond the examples here are the owner's to define (R5).
