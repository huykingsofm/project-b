package segmentlog

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/huykingsofm/project-b/shared/atomicfile"
	"github.com/huykingsofm/project-b/shared/channels"
	"github.com/huykingsofm/project-b/shared/logging"
)

// freeBuffers is how many buffers of written batches the writer keeps to fill again.
const freeBuffers = 8

// warnEvery is how often the writer says that it is behind.
const warnEvery = 10 * time.Second

// Options are the settings of a Writer.
type Options struct {
	// SegmentBytes is the size at which a segment is closed and the next record starts a new one. A
	// segment ends at a batch, so it can be larger by what one batch holds.
	SegmentBytes int64
	// SyncEvery is how often what was written is forced to disk (group commit), whatever the number
	// of batches in that time.
	SyncEvery time.Duration
	// BacklogWarnAt is how many batches may wait for the goroutine that writes before it is logged
	// that it is behind (once in 10 seconds at most); at least one. The batches that wait have no
	// limit: a log must not lose records, and the caller does not wait for the disk.
	BacklogWarnAt int
	// Meta is written in the header of every new segment: what the user of the log wants to know
	// of a segment without reading its records (an engine, a seed). Nil means an empty meta. A meta
	// is at most 64 KiB; a longer one is cut.
	Meta []byte
	// OnSync is called, by the goroutine of the Writer, after records were forced to disk, so that
	// whoever waits for them (see Synced) need not look again and again. It is called only when
	// there were some. It must not wait. Nil means none.
	OnSync func()
}

// batch is the records of one Commit.
type batch struct {
	buf     []byte // the frames of the records
	firstID uint64 // the ID of the first record
	lastID  uint64 // the ID of the last record
}

// Writer appends records to the segments of a log. Append and Commit only fill and hand over a
// buffer: the file is written, and synced every SyncEvery, by a goroutine of the Writer, so the
// caller never waits for the disk, however far behind that goroutine is. The
// methods can be called from any goroutine, one at a time; the engine that owns the log calls them
// from its own.
type Writer struct {
	// where it writes, and how
	dir  string
	opts Options

	// what is waiting to be written (mu protects these fields and closed): the records, how many
	// there are, the ID of the first and the ID of the next record
	mu             sync.Mutex
	pending        []byte
	pendingRecords int
	pendingFirst   uint64
	nextID         uint64
	closed         bool

	// the goroutine that writes the batches: the index of the next segment (used by that goroutine
	// only), the batches to write, the buffers given back, and done, closed when it ends
	next    uint64
	batches *channels.Unbounded[batch]
	free    chan []byte
	done    chan struct{}

	// what happened: the ID of the last record on the disk (0 for none), and the first failure
	synced  atomic.Uint64
	failure atomic.Pointer[error]
}

// Open opens the log in dir, which it creates when it does not exist. A crash can leave the last
// segment with a record that is not whole, or with no records: Open cuts the first off and removes
// the second, so that what is read afterwards is whole. The segment that the Writer starts is a new
// one, whose begin is the ID of the first record it is given.
func Open(dir string, opts Options) (*Writer, error) {
	if opts.SegmentBytes <= 0 || opts.SyncEvery <= 0 {
		return nil, ErrBadOptions
	}
	opts.BacklogWarnAt = max(opts.BacklogWarnAt, 1)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if err := repair(dir); err != nil {
		return nil, err
	}
	segments, err := Segments(dir)
	if err != nil {
		return nil, err
	}
	w := &Writer{
		dir: dir, opts: opts,
		batches: channels.NewUnbounded[batch](),
		free:    make(chan []byte, freeBuffers),
		done:    make(chan struct{}),
	}
	w.batches.WarnAbove(opts.BacklogWarnAt, warnEvery, func(waiting int) {
		logging.Warn("the writer of the log is behind", "dir", dir, "batches", waiting)
	})
	if len(segments) > 0 {
		w.next = segments[len(segments)-1].Index + 1
	}
	last, err := LastFrameID(dir)
	if err != nil {
		return nil, err
	}
	w.nextID = last + 1
	w.synced.Store(last) // what is in the log is on the disk
	go w.run()
	return w, nil
}

// Append adds a record to the buffer of the batch that Commit hands over, and returns its ID: the
// one after the last record of the log, appended or in it when it was opened, or 1 for a log that
// has none.
func (w *Writer) Append(payload []byte) (uint64, error) {
	if len(payload) > maxRecord {
		return 0, ErrTooLarge
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, ErrClosed
	}
	if w.pendingRecords == 0 {
		w.pendingFirst = w.nextID
	}
	w.pending = appendFrame(w.pending, w.nextID, payload)
	w.pendingRecords++
	w.nextID++
	return w.nextID - 1, nil
}

// LastID is the ID of the last record of the log, appended or in it when it was opened, or 0 when
// the log has none.
func (w *Writer) LastID() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.nextID - 1
}

// AsyncCommit hands the records that were appended since the last AsyncCommit to the goroutine that
// writes them. It returns the first error that writing the log has had, which is the same for every
// later call: a log that failed does not write anything more.
func (w *Writer) AsyncCommit() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrClosed
	}
	w.handOver()
	return w.Err()
}

// Synced is the ID of the last record that is on the disk, or 0 when none is: of the batches that
// Commit handed over, from the first, the ones that were written and forced to disk, so a record
// whose ID is no greater is not lost to a crash. What was in the log when the writer was opened
// counts. It is behind the records handed over by what is written and not synced yet, which is at
// most the batches of one SyncEvery. When the writer has failed it stops where it was.
func (w *Writer) Synced() uint64 { return w.synced.Load() }

// Err is the first error that writing or syncing the log has had, or nil.
func (w *Writer) Err() error {
	if p := w.failure.Load(); p != nil {
		return *p
	}
	return nil
}

// Close hands over what is pending, waits until everything is written and synced, and returns the
// first error of the log. Later calls return ErrClosed.
func (w *Writer) Close() error {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return ErrClosed
	}
	w.closed = true
	w.handOver()
	w.batches.Close()
	w.mu.Unlock()
	<-w.done
	return w.Err()
}

// handOver sends the pending records, if any. It is called with w.mu held.
func (w *Writer) handOver() {
	if len(w.pending) == 0 {
		return
	}
	// a batch is its records and a commit
	w.pending = appendCommit(w.pending, uint32(w.pendingRecords))
	w.pendingRecords = 0
	b := batch{buf: w.pending, firstID: w.pendingFirst, lastID: w.nextID - 1}
	select {
	case w.pending = <-w.free:
		w.pending = w.pending[:0]
	default:
		w.pending = nil
	}
	w.batches.Send(b)
}

func (w *Writer) fail(err error) {
	if w.failure.CompareAndSwap(nil, &err) {
		logging.Error("segmentlog failed and writes nothing more", "dir", w.dir, "err", err)
	}
}

// run writes the batches, and forces what is written to disk every SyncEvery.
func (w *Writer) run() {
	defer close(w.done)
	var (
		f       *os.File
		size    int64
		dirty   bool
		written = w.synced.Load() // the ID of the last record written to a file, synced or not
	)
	syncFile := func() {
		if err := f.Sync(); err != nil {
			w.fail(err)
		} else {
			before := w.synced.Swap(written)
			if w.opts.OnSync != nil && written > before {
				w.opts.OnSync()
			}
		}
		dirty = false
	}
	closeFile := func() {
		if f == nil {
			return
		}
		if dirty {
			syncFile()
		}
		if err := f.Close(); err != nil {
			w.fail(err)
		}
		f = nil
	}
	writeBatch := func(b batch) {
		if w.Err() == nil {
			if f != nil && size >= w.opts.SegmentBytes {
				closeFile()
			}
			if f == nil {
				var err error
				if f, size, err = w.create(b.firstID); err != nil {
					w.fail(err)
				}
			}
			if f != nil && w.Err() == nil {
				if _, err := f.Write(b.buf); err != nil {
					w.fail(err)
				} else {
					size += int64(len(b.buf))
					dirty = true
					written = b.lastID
				}
			}
		}
		select {
		case w.free <- b.buf[:0]:
		default:
		}
	}
	ticker := time.NewTicker(w.opts.SyncEvery)
	defer ticker.Stop()
	for {
		select {
		case <-w.batches.Ready():
			for _, b := range w.batches.TakeNow() {
				writeBatch(b)
			}
			if w.batches.Closed() && w.batches.Backlog() == 0 {
				closeFile()
				return
			}
		case <-ticker.C:
			if f != nil && dirty {
				syncFile()
			}
		}
	}
}

// create makes the next segment, with its header, for a batch whose first record has the ID begin.
func (w *Writer) create(begin uint64) (*os.File, int64, error) {
	meta := w.opts.Meta[:min(len(w.opts.Meta), maxMeta)]
	f, err := os.OpenFile(
		filepath.Join(w.dir, segmentName(w.next)), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644,
	)
	if err != nil {
		return nil, 0, err
	}
	// the file is not durable until its entry in the directory is
	if err := atomicfile.SyncDir(w.dir); err != nil {
		f.Close()
		return nil, 0, err
	}
	header := appendHeader(nil, begin, meta)
	if _, err := f.Write(header); err != nil {
		f.Close()
		return nil, 0, err
	}
	w.next++
	return f, int64(len(header)), nil
}
