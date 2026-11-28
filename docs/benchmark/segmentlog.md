# Benchmarks of the segment log

Conventions and how to run: [index](index.md). Behavior: [segmentlog](../segmentlog.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkAppendOnly` | `shared/segmentlog` | what the caller pays: `Append` of a record of 100 bytes, with the `Commit` and the writing left out of the time |
| `BenchmarkAppendAndCommit/records per tick=N` | `shared/segmentlog` | the throughput of the whole path: records of 100 bytes, `N` for each `Commit`, written to a temporary directory with segments of 64 MiB, a warning above 64 batches and a sync every second; per record, up to the `Close` that waits until all is written |
| `BenchmarkRead` | `shared/segmentlog` | `Reader.Next` over 65,536 records of 100 bytes |

## Results

| Benchmark | ns/op | B/op | allocs/op |
|---|---|---|---|
| AppendOnly | 101 | 300 | 1 |
| AppendAndCommit, 1 record per tick | 1289 | 516 | 4 |
| AppendAndCommit, 100 records per tick | 268 | 247 | 1 |
| AppendAndCommit, 1000 records per tick | 227 | 280 | 1 |
| Read | 122 | 138 | 3 |

- What the caller of `Append` pays is `AppendOnly`, about 100 ns here, with the goroutine that writes far behind: the batches that wait have no limit, so a caller that never waits allocates a buffer for each batch while the buffers that are written have not yet come back. The same benchmark on the code before the queue had no limit, on the same machine, was 41 ns and 17 B/op (a `Commit` waited for the writer then); a log at the pace of engines, which commit once a tick, gets its buffers back.
- `AppendAndCommit` includes the `Close` that waits until all is written, so it is the speed of the goroutine that writes: 1,289, 268 and 227 ns, against 1,748, 243 and 257 before, on the same machine; a `Commit` no longer waits, and the time of the whole path is the same.
- At 1 record per tick the time is the cost of one `write` call for each batch.
