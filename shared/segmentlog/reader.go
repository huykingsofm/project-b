package segmentlog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
)

// LastFrameID is the ID of the last record of the log in dir, or 0 when it has none. It reads the
// last segment that has a whole batch, which is the last one unless a crash cut its header or all
// its batches, and no other, so it does not depend on the length of the log.
func LastFrameID(dir string) (uint64, error) {
	segments, err := Segments(dir)
	if err != nil {
		return 0, err
	}
	for i, segment := range slices.Backward(segments) {
		last := i == len(segments)-1
		f, err := os.Open(segment.Path)
		if err != nil {
			return 0, err
		}
		s, err := newSegmentScanner(f)
		if errors.Is(err, errHeaderCut) && last {
			f.Close()
			continue
		}
		if err != nil {
			f.Close()
			return 0, fmt.Errorf("%s: %w", segment.Path, err)
		}
		for {
			if err = s.next(); err != nil {
				break
			}
		}
		f.Close()
		if !errors.Is(err, io.EOF) && !(errors.Is(err, errTorn) && last) {
			return 0, fmt.Errorf("%s: %w", segment.Path, err)
		}
		if s.committedRecords > 0 {
			return s.begin + uint64(s.committedRecords) - 1, nil
		}
	}
	return 0, nil
}

// Reader reads the records of a log in order.
type Reader struct {
	// the segments: which there are, the index of the one to open after the current one, and the
	// file, scanner and error of the current one
	segments []Segment
	next     int
	f        *os.File
	s        *segmentScanner
	err      error

	// the last segment may end with part of a batch that a crash cut, so its records are held back
	// until the commit of their batch is read: collecting is the records of the batch being read,
	// ready the records of a batch whose commit was read and that Next has not given yet. The other
	// segments are read as they come.
	buffering  bool
	collecting [][]byte
	ready      [][]byte
	readyPos   int
	payload    []byte

	// the IDs: of the first record that Next gives, of the current record and of the record that is
	// read next; and whether a segment was opened (the next one must begin where it ended)
	from   uint64
	id     uint64
	nextID uint64
	opened bool
}

// OpenReader reads the log in dir from the record with the ID from: it starts at the last segment
// that begins at or before from, or at the first when none does, and reads on to the end of the
// log. It looks at the headers of about log2(n) of the n segments and reads no record of the ones
// before. The records of that segment that come before from are not given. A last segment whose
// header was not finished when a crash came is not in the log.
func OpenReader(dir string, from uint64) (*Reader, error) {
	segments, err := Segments(dir)
	if err != nil {
		return nil, err
	}
	first, err := lastSegmentBeginningAtOrBefore(segments, from)
	if err != nil {
		return nil, err
	}
	return &Reader{segments: segments, next: max(first, 0), from: from}, nil
}

// Next moves to the next record, which has an ID of from or more, and reports whether there is
// one. It reports false at the end of the log and when there is an error, which Err returns. What
// follows the last whole batch of the last segment (a record cut off, or records whose commit is
// missing) is the end of the log, not an error: it is what a crash leaves.
func (reader *Reader) Next() bool {
	for reader.step() {
		if reader.id >= reader.from {
			return true
		}
	}
	return false
}

// Payload is the payload of the current record. It is valid until the next call of Next.
func (reader *Reader) Payload() []byte { return reader.payload }

// ID is the ID of the current record.
func (reader *Reader) ID() uint64 { return reader.id }

// SegmentIndex is the index of the segment of the current record.
func (reader *Reader) SegmentIndex() uint64 { return reader.segments[reader.next-1].Index }

// Meta is the meta of the header of the segment of the current record.
func (reader *Reader) Meta() []byte { return reader.s.meta }

// Err is the error that stopped Next, or nil.
func (reader *Reader) Err() error { return reader.err }

// Close releases the file that is open.
func (reader *Reader) Close() error {
	reader.closeFile()
	return nil
}

// step moves to the next record, whatever its ID.
func (reader *Reader) step() bool {
	for reader.err == nil {
		if reader.readyPos < len(reader.ready) {
			reader.payload = reader.ready[reader.readyPos]
			reader.readyPos++
			reader.id, reader.nextID = reader.nextID, reader.nextID+1
			return true
		}
		if reader.s == nil && !reader.openNext() {
			return false
		}
		err := reader.s.next()
		switch {
		case err == nil && reader.s.commit:
			// the end of a batch: its records are whole, and the next calls give them
			reader.ready, reader.collecting = reader.collecting, reader.ready[:0]
			reader.readyPos = 0
		case err == nil && reader.buffering:
			reader.collecting = append(reader.collecting, bytes.Clone(reader.s.payload))
		case err == nil:
			reader.payload = reader.s.payload
			reader.id, reader.nextID = reader.nextID, reader.nextID+1
			return true
		case errors.Is(err, io.EOF), errors.Is(err, errTorn) && reader.buffering:
			// the end of the segment, or of what a crash left of the last one: the records of a
			// batch that was not committed are dropped
			reader.closeFile()
			if reader.buffering {
				reader.next = len(reader.segments)
			}
		default:
			reader.err = fmt.Errorf("%s: %w", reader.segments[reader.next-1].Path, err)
		}
	}
	return false
}

func (reader *Reader) openNext() bool {
	if reader.next >= len(reader.segments) {
		return false
	}
	seg := reader.segments[reader.next]
	f, err := os.Open(seg.Path)
	if err != nil {
		reader.err = err
		return false
	}
	s, err := newSegmentScanner(f)
	last := reader.next == len(reader.segments)-1
	if err != nil {
		f.Close()
		if last && errors.Is(err, errHeaderCut) { // made but not finished when the crash came
			reader.next++
			return false
		}
		reader.err = fmt.Errorf("%s: %w", seg.Path, err)
		return false
	}
	if reader.opened && s.begin != reader.nextID {
		f.Close()
		reader.err = fmt.Errorf(
			"%s: %w: it begins at the ID %d and the segment before it ends at %d",
			seg.Path, ErrCorrupt, s.begin, reader.nextID-1,
		)
		return false
	}
	reader.f, reader.s, reader.buffering, reader.opened = f, s, last, true
	reader.nextID = s.begin
	reader.collecting, reader.ready, reader.readyPos = reader.collecting[:0], reader.ready[:0], 0
	reader.next++
	return true
}

func (reader *Reader) closeFile() {
	if reader.f != nil {
		reader.f.Close()
	}
	reader.f, reader.s = nil, nil
}

// lastSegmentBeginningAtOrBefore is the position in segments of the last segment whose begin is no
// greater than id, or -1 when there is none: a binary search that reads the header of about
// log2(n) segments, since the begins grow with the index. A last segment whose header was not
// finished is not before anything.
func lastSegmentBeginningAtOrBefore(segments []Segment, id uint64) (int, error) {
	var searchErr error
	after := sort.Search(len(segments), func(i int) bool {
		begin, _, err := readHeader(segments[i].Path)
		if errors.Is(err, errHeaderCut) && i == len(segments)-1 {
			return true
		}
		if err != nil && searchErr == nil {
			searchErr = fmt.Errorf("%s: %w", segments[i].Path, err)
		}
		return err != nil || begin > id
	})
	if searchErr != nil {
		return 0, searchErr
	}
	return after - 1, nil
}

// readHeader reads the begin and the meta of the header of a segment.
func readHeader(path string) (begin uint64, meta []byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, nil, err
	}
	defer f.Close()
	s, err := newSegmentScanner(f)
	if err != nil {
		return 0, nil, err
	}
	return s.begin, s.meta, nil
}
