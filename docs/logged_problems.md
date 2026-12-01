# What the platform logs when something is not as expected

`platform/runtime/router` and `platform/runtime/engine` (`tick_times.go`). Nothing is given to a monitoring system: the router and the engines write lines with `shared/logging` ([logging](logging.md)), and what reads them is outside. Nothing is counted for this: a place where something unexpected happens logs it at once, with where it came from and where it was going. A counter is added to such a place when something needs one.

## Messages

| What happened | Where | The warning |
|---|---|---|
| more than `engine.Options.MessageBacklogWarnAt` (4096) messages wait for an engine, which takes them at its tick | `router.NewChannel` | `the messages that wait for an engine are many`, with `engine` and `waiting`, at most once in 10 seconds |
| a message came back to a sender that is gone | `Router.Return` | `returned sim lost: its sender is gone`, with `from`, `dest` and `reason` |

- These are not expected, so each is logged: a log that fills with them says that a receiver is too slow, which is to be solved, not to be hidden by a count. The queues of messages have no limit, so no message is refused for a full queue and none is lost for it; a message to an engine that is retired or not started yet is an ordinary refusal and is not logged.
- A message that is lost is one that its sender cannot take back, because the sender is gone.

## Queues with no limit

| Queue | Where | The warning, when more than the length wait |
|---|---|---|
| the log of the program | `shared/logging` | `the queue of the log is long`, with `backlog`; `WithBacklogWarnAt` (4096) |
| the checkpoints to write | `checkpoint.FileWriter` | `the checkpoints that wait to be written are many`, with `waiting`; the second argument of `NewFileWriter` |
| the batches of the event log to write | `segmentlog.Writer` | `the writer of the log is behind`, with `dir` and `batches`; `Options.BacklogWarnAt` |
| the events of the engines that wait for the hub | `delivery.Hub` | none: with the server full (one processor, 1,000 players) it grows with the work that is late, and the memory with it ([load](benchmark/load.md#the-memory-of-a-server-that-is-full)) |
| the events of the engines for the connections | `delivery.Hub` | `the queue of the dispatcher is long`, with `backlog`; `Config.BacklogWarnAt` |

- Each warns at most once in 10 seconds (the log, once in a flush period) and nothing is dropped or refused for it: what is long is for whoever reads the log to find out why. The one queue that is bounded is what the clients send: the commands of an engine (`QueueSize`).

## Time of the ticks

| What | Value |
|---|---|
| measured | the time of each tick of an engine, from the start of `Step` to its end |
| classes | the class `i` holds the ticks that took less than 2^i microseconds and at least half of that; the last holds the ticks of 65 ms and more |
| logged | every `engine.log_tick_times_every_ticks` (6000) ticks, an information line with the engine, the ticks counted, `p50` and `p99` (the upper bound of the class that holds them), the longest and how many ticks fell in each class; then the count starts again |

- This is a measure, not a problem, so it is a summary of many ticks.
- The engine reads the clock to measure its ticks and to nothing else: what it does does not depend on it, so a replay is not changed.

## Not here

- The number of players and the capacity of a zonelayer are of the game, not of a platform that runs any state; they come with the game.
- No metrics format (Prometheus or other): the lines are the only output.
