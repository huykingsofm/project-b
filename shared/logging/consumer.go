package logging

import (
	"io"
	"sync"
)

// NewWriterConsumer returns a Consumer that writes every batch to w as lines of key=value pairs,
// for example os.Stderr or a file.
func NewWriterConsumer(writer io.Writer) Consumer { return &writerConsumer{w: writer} }

// Consumer takes the entries of the log out of memory. Init calls Consume on a goroutine of its
// own, so a Consumer is never called by two goroutines at a time.
type Consumer interface {
	// Consume handles a batch of entries, in the order they were made. An error is reported on
	// stderr and the batch is not offered again. The slice is the log's to fill again once Consume
	// returns, so it is not kept: what is to be kept is copied.
	Consume(entries []Entry) error
}

// writerConsumer encodes entries as lines and writes a batch with one Write.
type writerConsumer struct {
	mu  sync.Mutex
	w   io.Writer
	buf []byte
}

func (writerConsumer *writerConsumer) Consume(entries []Entry) error {
	writerConsumer.mu.Lock()
	defer writerConsumer.mu.Unlock()
	writerConsumer.buf = writerConsumer.buf[:0]
	for _, e := range entries {
		writerConsumer.buf = appendEntry(writerConsumer.buf, e)
	}
	_, err := writerConsumer.w.Write(writerConsumer.buf)
	return err
}
