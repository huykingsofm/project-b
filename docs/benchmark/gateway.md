# Benchmarks of the WebSocket libraries of the gateway

Conventions and how to run: [index](index.md). The choice they make: [proposed designs](../../plan/en/proposed-designs.md#early-playable-slice-phase-2).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkTickToConnections/<n> connections` | `server/gateway` | one tick of one engine with one event of 2,300 bytes, from the emit to the hub until every client has read the frame: the hub, the goroutine and the write of each session, the socket, and the read and decode of the client, all in one process |
| `wsbench run -lib <name> -conns <n>` | a throw-away tool, not kept | one library as the server of the gateway, in a process of its own on 4 CPUs, with the clients in another on 8: every connection is given a frame of 2,300 bytes at every tick (50 ms), made new for the connection, and sends a command of 25 bytes each second; 3 s of warm up, then 20 s measured |

- The tool was removed when `gws` was chosen: this file is its method and its numbers, and the gateway gets a benchmark of its own with the real session. A tool that runs one library compares nothing.
- The libraries are `lxzan/gws` v1.10.2, `gobwas/ws` v1.5.0, `coder/websocket` v1.8.15 and `gorilla/websocket` v1.5.3, each as it is meant to be used: `gws` writes with `WriteAsync` and reads with its own loop; the other three read in one goroutine and write in another, from a queue of 64 frames, which is the shape of the gateway (two goroutines for each connection). Compression is off.
- The clients are made by hand (the handshake and the frames), so that the load is the same for every library, and the latency of a frame is the time from the start of its tick to the moment a client has read it.
- A run of 3 is made for each size, with the order of the libraries changed from one run to the next, and the table has the median. The machine is WSL2 and not idle, so the numbers tell the libraries apart and are not the numbers of a server.
- The slow clients are connections that finish the handshake and never read, with the buffers of the sockets set to 32 KB, so that a queue fills in seconds; the server must close each of them (4003) and the others must not notice.

## Results

The gateway with the session of `gws` (the clients are in the same process, not on other CPUs):

| Case | ns/op | B/op | allocs/op |
|---|---|---|---|
| TickToConnections, 150 connections | 792,000 | 896,800 | 3,021 |
| TickToConnections, 2,000 connections | 9,074,000 | 11,995,000 | 40,077 |

- A tick for 2,000 connections is 9 ms from the emit to the last client, with 20 allocations for each connection, of which the frame for the connection (2,300 bytes) is the one that is large. A session has two goroutines here (the one that reads the socket, and the one that writes what the hub gives it); in the benchmark of the libraries below `gws` had one, since its write was called from the loop of the tick.

The four libraries, as the server of the gateway:

500 connections (10,000 frames a second, 5 MB a second):

| Library | p50 ms | p99 ms | max ms | server CPU (cores) | RSS MB | KB for a connection | goroutines | GC pause ms |
|---|---|---|---|---|---|---|---|---|
| gws | 1.7 | 3.4 | 4.7 | 0.17 | 34 | 54 | 503 | 7 |
| gorilla | 1.8 | 3.6 | 5.9 | 0.18 | 33 | 51 | 1,003 | 8 |
| coder | 1.8 | 3.8 | 6.6 | 0.19 | 37 | 59 | 1,003 | 7 |
| gobwas | 1.8 | 5.7 | 8.0 | 0.19 | 23 | 33 | 1,003 | 21 |

2,000 connections (40,000 frames a second, 92 MB a second):

| Library | p50 ms | p99 ms | max ms | server CPU (cores) | RSS MB | KB for a connection | goroutines | GC pause ms |
|---|---|---|---|---|---|---|---|---|
| gws | 4.5 | 9.8 | 15.7 | 0.61 | 99 | 47 | 2,003 | 8 |
| gorilla | 4.9 | 11.8 | 19.3 | 0.68 | 97 | 46 | 4,003 | 10 |
| coder | 5.1 | 12.5 | 16.4 | 0.72 | 115 | 55 | 4,003 | 10 |
| gobwas | 5.3 | 15.3 | 23.7 | 0.70 | 63 | 28 | 4,003 | 25 |

500 connections and 20 that do not read (one run): every library closed all 20 (`queue_full` 20), and the p99 of the others was 3.5 ms (gws), 3.8 (gorilla), 3.8 (coder) and 5.5 (gobwas), as without them.

- No frame was lost and no tick of the server was late (the server needs 0.6 ms to give 500 connections a frame, and 3.1 ms to give 2,000) with any library.
- `gws` has the lowest p99 and the lowest CPU at both sizes, with half the goroutines (it has none to write). `gobwas` takes the least memory, 28 KB for a connection, and has the slowest p99 and the longest GC pauses; why is not looked into.
- The p99 is of the time that a frame waits at the clients as well, which share the machine; the order of the libraries is the same in all three runs of each size.
