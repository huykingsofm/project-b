# Small shared libraries

Four libraries of `shared` that import nothing of the project but `shared` itself: `atomicfile`, `rand`, `bitset` and `channels`. The larger ones have a document of their own: [logging](logging.md) and [segmentlog](segmentlog.md); the others are listed in [simulation](simulation.md#shared-libraries-and-configuration).

## atomicfile

`shared/atomicfile`. Writes a file so that it is on the disk whole or not there at all, and syncs directories. It imports nothing of the project.

### Entry points

| Call | What it does |
|---|---|
| `atomicfile.Write(path, data)` | makes the directory of `path` when it is not there, writes `path + ".tmp"`, syncs it, renames it to `path`, and syncs the directory; a file already at `path` is replaced whole |
| `atomicfile.Stamped(name, now)` | the name of a file put aside: `<origin>.<now>.<ext>`, with `now` in UTC to the nanosecond (`20060102T150405` + 9 digits + `Z`), so that a file put aside before under the same name is not written over |
| `atomicfile.SyncDir(dir)` | forces the entries of a directory to disk, so that a file made, renamed or deleted in it is there after a crash |

- A temporary file that a crash left is not the file; the next `Write` of the same path writes over it.
- Used by the checkpoint files ([checkpoint](checkpoint.md)), the cache of the recovery line ([replay](replay.md)) and the segment log ([segmentlog](segmentlog.md)).

## rand

`shared/rand`. The random numbers of one owner, such as an engine, with their place written to bytes and read back, so that a run goes on with the numbers it would have drawn. It is the PCG of `math/rand/v2` and the methods of its `Rand`. It imports of the project only `shared/codec/binary`.

| Call | What it does |
|---|---|
| `rand.NewPCG(seed1, seed2)` | makes the random numbers of a PCG that the two seeds decide; the same seeds give the same numbers |
| the methods of `math/rand/v2`'s `Rand` | `IntN`, `Float64`, `Shuffle`, ... : `rand.Rand` holds a `*rand.Rand` of the standard package, so they are its methods |
| `Encode(w)` | writes where the PCG is, as bytes with their length |
| `rand.Decode(r)` | reads what `Encode` wrote: random numbers that go on from that place; an error for bytes that are not a place |

- The engine makes its random numbers from the seed of the cluster and its own ID (`rand.NewPCG(seed, uint64(id))`), writes them in its checkpoint, and gives the standard `Rand` to its actions (`Context.Rand`).
- A checkpoint holds the place and not the seeds, and a replay that starts from it draws what the first run drew after it.

## bitset

`shared/bitset`. A fixed number of bits. The package imports nothing of the project.

### Array

`Array` is K bits, numbered from 0 to K-1, all clear when made. 1 bit each: K bits take `ceil(K/64)` words of 8 bytes.

| Method | Result |
|---|---|
| `New(k)` | an `*Array` of `k` bits; `ErrNegativeLength` when `k` is below zero |
| `Len()` | `K` |
| `Get(i)` | whether bit `i` is set |
| `Set(i)` | sets bit `i`; reports whether `i` is inside the array |
| `Clear(i)` | clears bit `i`; reports whether `i` is inside the array |
| `Count()` | how many bits are set |
| `AnyInRange(lo, n)` | whether any of the `n` bits from `lo` is set; the part outside the array is clear; one word read for each 64 bits |
| `Words()`, `FromWords(k, words)` | the bits as the words they are kept in (a copy), and the array made from them; `ErrWords` when the number of words is not the one `k` bits take, and the bits past `k` are cleared |
| `Clone()` | a copy that shares nothing with the array |

- `AnyInRange` takes about 3 ns for any short range, so a range of 1 to 3 bits is cheaper read with `Get`.
- A bit outside `0..K-1` reads as clear and cannot be changed, and nothing panics.
- Not safe for a writer and a reader at the same time; an `Array` that is no longer changed can be read by many goroutines.

Benchmarks against `[]bool`: [bitset](benchmark/bitset.md).

## channels

`shared/channels`. Small helpers for queues between goroutines.

### Entry points

| Call | What it does |
|---|---|
| `channels.Drain(ch)` | takes what is in a Go channel when it is called, and no more |
| `channels.NewUnbounded[T]()` | a queue with no limit: any goroutine fills it, one takes from it |
| `u.Send(v)` | puts a value in; never waits; false once the queue is closed |
| `u.TakeNow()` | takes everything that waits, in order, without waiting |
| `u.Take(ctx)` | waits for something and takes it all; false when the context ends or the queue is closed and empty |
| `u.Recycle(batch)` | gives back a batch that was taken and is no longer used, so that a queue taken at a steady rate allocates nothing |
| `u.Ready()`, `u.Closed()` | a channel that gets a value when something was sent or the queue closed, for a goroutine that waits on this and something else; whether `Close` was called |
| `u.WarnAbove(limit, every, warn)` | calls `warn` with the length when a send makes it longer than `limit`, at most once in `every`; set before use |
| `u.Backlog()`, `u.Close()` | how many wait; stops the queue: what was sent stays to be taken |

- A value that was sent is there to be taken at once: it is a list under a lock, with no goroutine of its own.

Benchmarks: [channels](benchmark/channels.md).

## spatialgrid

`shared/spatialgrid`. Two indexes by the cells of a grid, to find what is in an area without looking at all of it: `Points`, a point for each key (the bodies of the characters that see), and `Boxes`, the boxes that a key covers, each filed in every cell that it touches (the footprints of the entities, [sight](sight.md)). The package imports only the standard library; it knows points, boxes and keys, not what they stand for.

### Entry points

| Call | What it does |
|---|---|
| `spatialgrid.NewPoints[K, V](cellSize)` | an empty `Points[K, V]`; `ErrCellSize` when the size is not a power of two (1 to 2^30), so the cell of a position is a shift; `K` is `cmp.Ordered`, `V` is what goes with each point (the sight of a character; `struct{}` for none) |
| `p.Set(key, x, y, value)` | puts a key at a position with a value, or moves it: inside its cell only the entry changes |
| `p.Get(key)`, `p.Remove(key)` | the `Point[K, V]` (`Key`, `X`, `Y`, `Value`) of a key, when it is in; takes a key out (false when it was not there), and a cell left empty is given up |
| `p.Cells(area)` | an `iter.Seq2[Box, []Point[K, V]]`: each cell that holds points and that the area (a `Box`, both corners included) touches, with the box of the cell (both corners included) and all its points, by key, in the area or not; a caller takes the whole cell, or none of it, or looks at each point; the points are not to be changed or kept |
| `p.Len()`, `p.Clone()` | how many points; a copy that shares nothing |
| `spatialgrid.NewBoxes[K](cellSize)` | an empty `Boxes[K]`, the same sizes |
| `b.Set(key, boxes)`, `b.Get(key)`, `b.Remove(key)` | gives a key its boxes in place of the ones it had (no box takes it out); the boxes of a key; takes it out |
| `b.Cells(area)` | each cell that holds boxes and that the area touches, with the box of the cell and the `BoxEntry`s filed in it (`Key`, `Box`), by key and then by the order of the boxes of the key; a key whose boxes touch several cells is given in each, so a caller that wants each key once keeps the ones it took |
| `b.Len()`, `b.Clone()` | how many keys; a copy that shares nothing |

- Each point of `Points` is in one cell, however large the thing it stands for, so a query gives each point once and looks up no key; a thing that is seen by its whole shape goes in `Boxes`. The area to ask for is grown by the reach of what is looked for.
- The order of `Cells` is a function of the points and nothing else: by cell, by row and then by column, and in a cell by key. No Go map is in it, so a replay reads the same order.
- It is made of sorted arrays, so `Set` and `Remove` are a binary search and a move of a few elements. A cell that nothing is in takes no room, so the size of the map does not matter.
- The index must not change while the cells of `Cells` are read. Not safe for a writer and a reader at the same time; what another goroutine reads is a `Clone`.
