package checkpoint

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/channels"
	"github.com/huykingsofm/project-b/shared/logging"
)

// warnEvery is how often the writer says that many checkpoints wait.
const warnEvery = 10 * time.Second

// offeredCheckpoint is a checkpoint that an engine took and that waits to be written.
type offeredCheckpoint struct {
	engine sim.StateID
	tick   uint64
	encode func() ([]byte, error)
}

// FileWriter writes the checkpoints of the engines of a cluster to files under its directory, one
// after the other, on one goroutine of its own: the engines hand it what they took at the end of a
// tick and go on at once. Its queue has no limit and no checkpoint is dropped for it: when more
// than a number wait it is logged as a warning, since the disk is then slower than the engines. A
// checkpoint that comes after Close is dropped, and so is one that cannot be encoded or written;
// both are logged and counted, and the engines are not told: it is never worth stopping a tick for.
type FileWriter struct {
	// where it writes
	dir string

	// the checkpoints that engines offered and that wait to be written; done closes when the
	// goroutine has written what was in it
	queue *channels.Unbounded[offeredCheckpoint]
	done  chan struct{}

	// how many checkpoints were written, dropped and failed
	written atomic.Uint64
	dropped atomic.Uint64
	failed  atomic.Uint64
}

// NewFileWriter makes a writer of the checkpoints of a cluster under dir, which logs a warning when
// more than warnAbove checkpoints wait to be written, and starts its goroutine. Close stops it.
func NewFileWriter(dir string, warnAbove int) *FileWriter {
	w := &FileWriter{
		dir: dir, queue: channels.NewUnbounded[offeredCheckpoint](), done: make(chan struct{}),
	}
	w.queue.WarnAbove(warnAbove, warnEvery, func(waiting int) {
		logging.Warn("the checkpoints that wait to be written are many", "waiting", waiting)
	})
	go w.run()
	return w
}

// Offer hands a checkpoint of an engine to be written, without waiting. encode makes its bytes and
// is called on the goroutine of the writer. A checkpoint offered after Close is dropped and logged.
func (fileWriter *FileWriter) Offer(engine sim.StateID, tick uint64,
	encode func() ([]byte, error)) {
	if !fileWriter.queue.Send(offeredCheckpoint{engine: engine, tick: tick, encode: encode}) {
		fileWriter.drop(engine, tick, "the writer of the checkpoints is closed")
	}
}

// Close writes the checkpoints that wait in the queue and returns when they are written. A
// checkpoint offered after it is dropped. It may be called again.
func (fileWriter *FileWriter) Close() {
	fileWriter.queue.Close()
	<-fileWriter.done
}

// Written is how many checkpoints the writer has written.
func (fileWriter *FileWriter) Written() uint64 { return fileWriter.written.Load() }

// Dropped is how many checkpoints the writer did not take: they were offered after it was closed.
func (fileWriter *FileWriter) Dropped() uint64 { return fileWriter.dropped.Load() }

// Failed is how many checkpoints could not be encoded or written.
func (fileWriter *FileWriter) Failed() uint64 { return fileWriter.failed.Load() }

// drop counts and logs a checkpoint that is not written.
func (fileWriter *FileWriter) drop(engine sim.StateID, tick uint64, why string) {
	fileWriter.dropped.Add(1)
	logging.Warn("a checkpoint is dropped", "engine", engine, "tick", tick, "why", why)
}

// run writes the checkpoints of the queue, in the order they came, until the queue is closed and
// empty.
func (fileWriter *FileWriter) run() {
	defer close(fileWriter.done)
	for {
		batch, ok := fileWriter.queue.Take(context.Background())
		if !ok {
			return
		}
		for _, c := range batch {
			fileWriter.write(c)
		}
	}
}

// write encodes a checkpoint and writes its file. One that cannot be is logged here, where it
// ends, and counted.
func (fileWriter *FileWriter) write(c offeredCheckpoint) {
	data, err := c.encode()
	if err == nil {
		err = writeFile(fileWriter.dir, c.engine, c.tick, data)
	}
	if err != nil {
		fileWriter.failed.Add(1)
		logging.Error(
			"a checkpoint could not be written", "engine", c.engine, "tick", c.tick, "err", err,
		)
		return
	}
	fileWriter.written.Add(1)
}
