# Benchmarks of the protocol

Conventions and how to run: [index](index.md). Behavior: [protocol](../protocol.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkEncoder/<case>` | `server/adapters/deliverygame/protobufencoder` | the bytes of an event (once for an event, on the goroutine of the hub) and of the state of a zonelayer of 150 entities |
| `BenchmarkAppendServerFrame/<case>` | `server/gateway/frames` | the frame of one tick for one connection: the header and the shared block, and a beat |

## Results

| Case | ns/op | B/op | allocs/op |
|---|---|---|---|
| EncodeEvent of a move | 666 | 512 | 11 |
| EncodeEvent of a character that enters | 856 | 632 | 12 |
| EncodeEvent of an event that a client is never told | 3 | 0 | 0 |
| EncodeZoneLayerView of 150 entities | 57,100 | 41,625 | 605 |
| AppendServerFrame of a tick of 150 events | 207 | 160 | 3 |
| AppendServerFrame of a beat | 165 | 160 | 3 |

- An event is encoded once, however many connections receive it, so 150 moves of a tick are about 100 µs on the goroutine of the hub. The 11 allocations are the messages (the move, its position and the path) and their bytes made by the library; a hand-written entry (`protowire`) is the way down if the profile asks for it, and the tests do not change.
- The frame of a tick for a connection costs the header and no copy of an event more than the one append of the block: 207 ns with 150 events, and 165 ns with none. The 3 allocations are the library making the header, 160 bytes; writing the header by hand takes them away.
- A state of 150 entities is 56 µs, off the goroutine of the hub and only when a connection asks.
