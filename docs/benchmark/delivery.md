# Benchmarks of the delivery

Conventions and how to run: [index](index.md). Behavior: [delivery](../delivery.md).

## One tick of one engine

| Name | Package | Measures |
|---|---|---|
| `BenchmarkHubTickOfOneEngine` | `platform/runtime/delivery` | the Hub handling one `Emit`: the events (all in one public channel, encoded once, with a toy encoder) and the frame given to the queue of every connection, which read |

| Connections | Events | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| 150 | 0 (a beat) | 16,211 | 7,305 | 151 |
| 150 | 150 | 42,200 | 37,649 | 472 |
| 2,000 | 0 (a beat) | 246,052 | 96,102 | 2,001 |
| 2,000 | 150 | 503,430 | 446,699 | 4,190 |

- A beat costs about 110 to 125 ns for each connection, and the 150 events add about 130 to 170 ns for each connection; the cost is the frame allocated for each connection (one allocation each), and not the events, which are encoded once.
- A world of 14 zonelayers of 150 connections, each with 150 events a tick, costs the dispatcher about 0.6 ms of every tick, one goroutine's worth, with a toy encoder; the encoder of the wire (protobuf) and `ApplyEvent` of the game are not in it.
- The Hub is not measured with the stable copies and the state requests: they run on a goroutine of their own.
