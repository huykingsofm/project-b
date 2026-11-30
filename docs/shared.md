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

`shared/spatialgrid`. An index of boxes by the cells of a grid, to find the boxes in an area without looking at all of them. The package imports only `cmp`, `iter` and the standard library; it knows boxes and keys, not what they stand for.

### Entry points

| Call | What it does |
|---|---|
| `spatialgrid.New[K](cellSize)` | an empty `Grid[K]`; `ErrCellSize` when the size is not a power of two (1 to 2^30), so the cell of a position is a shift; `K` is `cmp.Ordered` |
| `g.Set(key, box)` | puts a box under a key, or moves the key: the cells it is filed under change only when the box touches other cells; `ErrBox` (nothing changes) for corners the wrong way round or a box of more than `MaxCellsPerBox` (4,096) cells |
| `g.Remove(key)` | takes a key out; false when it was not there; a cell left empty is given up |
| `g.Within(area)` | an `iter.Seq[K]` of the keys of the boxes that share a position with the area |
| `g.Box(key)`, `g.Len()`, `g.Cells()`, `g.CellSize()` | the box of a key; how many boxes; how many cells hold something; the size of a cell |
| `g.Clone()` | a copy that shares nothing: four allocations, whatever the number of boxes |

- A `Box` has both corners included, as `state.Rect` does. A box is filed under every cell it touches, so a box of any size is found.
- The order of `Within` is a function of the boxes and nothing else: the cells that the area touches by row and then by column, and in a cell by key. A box that touches several cells of the area is given once, in the first of them. No Go map is in it, so a replay reads the same order.
- A grid is made of sorted arrays (the cells that hold something, the keys of each, the boxes by key), so `Set` and `Remove` are a binary search and a move of a few elements: about 70 ns for a move in a grid of 150 boxes. A cell that nothing touches takes no room, so the size of the map does not matter.
- The grid must not change while the keys of `Within` are read.
- Not safe for a writer and a reader at the same time; what another goroutine reads is a `Clone`.

Benchmarks: [grid](benchmark/grid.md).

