# Benchmarks of channels

Conventions and how to run: [index](index.md). Behavior: [channels](../shared.md#channels).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkUnboundedSend` | `shared/channels` | a send, and every 64 sends the take of what waits, which the taker gives back |
| `BenchmarkUnboundedSendFromManyGoroutines` | `shared/channels` | the same from as many goroutines as the run has CPUs, to one queue |

## Results

| Benchmark | CPUs | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| UnboundedSend | 1 | 8.4 | 0 | 0 |
| UnboundedSend | 4 | 8.6 | 0 | 0 |
| UnboundedSendFromManyGoroutines | 1 | 8.1 | 0 | 0 |
| UnboundedSendFromManyGoroutines | 4 | 24.2 | 0 | 0 |

- A send is a lock and an append, about 8 ns, and allocates nothing when the taker gives back what it took.
- From four goroutines to one queue a send is 24 ns: they wait for each other's lock for the time of an append. A queue for each receiver, as the router has, does not meet that.
