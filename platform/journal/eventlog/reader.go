package eventlog

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/segmentlog"
)

// EngineDir returns the directory of an engine under dir, which its ID names: it holds the log of
// the engine, and its checkpoints beside it. An engine that has no log has no directory, which
// reads as an empty log.
func EngineDir(dir string, engine sim.StateID) string {
	return filepath.Join(dir, engineDirName(engine))
}

// Engines returns the engines that have a log under dir, in the order of their IDs. A directory
// that is not the log of an engine is not one of them.
func Engines(dir string) ([]sim.StateID, error) {
	dirs, err := engineDirs(dir)
	if err != nil {
		return nil, err
	}
	out := make([]sim.StateID, 0, len(dirs))
	for id := range dirs {
		out = append(out, id)
	}
	slices.Sort(out)
	return out, nil
}

// ReadAll reads every record of the log of an engine under dir, in the order they were written.
func ReadAll(dir string, engine sim.StateID, codecs *sim.Codecs) ([]Record, error) {
	r, err := ReadFileLog(dir, engine, 0, codecs)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var out []Record
	for r.Next() {
		out = append(out, r.Record())
	}
	return out, r.Err()
}

// FileLogReader reads the records of the log of one engine, in the order they were written.
type FileLogReader struct {
	// what it reads: the engine, the codecs, and the segment reader
	engine sim.StateID
	codecs *sim.Codecs
	r      *segmentlog.Reader

	// where it is: the current record, what is left of the frame it is in, and the tick of it
	rec       Record
	frame     *binary.Reader
	frameTick uint64

	// the info of the segment of the current record
	info      segmentInfo
	infoIndex uint64
	haveInfo  bool

	err error
}

// ReadFileLog reads the log that a FileLog wrote under dir for an engine, from fromTick: it starts
// in the segment that holds that tick, found by the headers of the segments, and gives only the
// records of that tick and later ones.
func ReadFileLog(
	dir string, engine sim.StateID, fromTick uint64, codecs *sim.Codecs,
) (*FileLogReader, error) {
	r, err := segmentlog.OpenReader(EngineDir(dir, engine), fromTick)
	if err != nil {
		return nil, err
	}
	return &FileLogReader{engine: engine, codecs: codecs, r: r}, nil
}

// Next moves to the next record and reports whether there is one. It reports false at the end of
// the log, and when there is an error, which Err returns. A tick with no record has a frame and no
// record, so it is passed over.
func (fileLogReader *FileLogReader) Next() bool {
	for fileLogReader.err == nil {
		if fileLogReader.frame != nil && fileLogReader.frame.Left() > 0 {
			data := fileLogReader.frame.Bytes()
			if err := fileLogReader.frame.Err(); err != nil {
				fileLogReader.err = fmt.Errorf(
					"segment %d: the frame of the tick %d: %w", fileLogReader.infoIndex,
					fileLogReader.frameTick, err,
				)
				return false
			}
			rec,
				err := decodeRecord(fileLogReader.codecs, fileLogReader.engine,
				fileLogReader.info.Version, fileLogReader.frameTick, data)
			if err != nil {
				fileLogReader.err = fmt.Errorf("segment %d: the tick %d: %w",
					fileLogReader.infoIndex, fileLogReader.frameTick, err)
				return false
			}
			fileLogReader.rec = rec
			return true
		}
		if !fileLogReader.r.Next() {
			break
		}
		if index := fileLogReader.r.SegmentIndex(); !fileLogReader.haveInfo ||
			index != fileLogReader.infoIndex {
			info, err := parseSegmentMeta(fileLogReader.r.Meta())
			if err != nil {
				fileLogReader.err = fmt.Errorf("segment %d: %w", index, err)
				return false
			}
			if info.Engine != fileLogReader.engine {
				fileLogReader.err = fmt.Errorf(
					"segment %d is the log of %v, not of %v", index, info.Engine,
					fileLogReader.engine,
				)
				return false
			}
			fileLogReader.info, fileLogReader.infoIndex, fileLogReader.haveInfo = info, index, true
		}
		fileLogReader.frame, fileLogReader.frameTick = binary.NewReader(fileLogReader.r.Payload()),
			fileLogReader.r.ID()
	}
	if fileLogReader.err == nil {
		fileLogReader.err = fileLogReader.r.Err()
	}
	return false
}

// Record is the current record.
func (fileLogReader *FileLogReader) Record() Record { return fileLogReader.rec }

// Seed is the seed of the cluster, from the meta of the segment of the current record.
func (fileLogReader *FileLogReader) Seed() uint64 { return fileLogReader.info.Seed }

// Err is the error that stopped Next, or nil.
func (fileLogReader *FileLogReader) Err() error { return fileLogReader.err }

// Close releases the files that are open.
func (fileLogReader *FileLogReader) Close() error { return fileLogReader.r.Close() }

// Source gives the records of one engine in the order they were recorded, one at a time: the log
// of a run that lasted hours does not fit in memory. A FileLogReader is one, and so is any other
// place the records of an engine can be read from, in memory or not.
type Source interface {
	Next() bool
	Record() Record
	Err() error
	Close() error
}

// Seeded is a Source that knows the seed of the run it was recorded in, as the files of a FileLog
// do. A replay refuses a log whose seed is not the one of the builder.
type Seeded interface {
	Seed() uint64
}

// FileLogs is the logs of the engines of a cluster that a FileLog wrote under a directory: the
// logs are opened one at a time and read as a replay goes on.
type FileLogs struct {
	dir     string
	codecs  *sim.Codecs
	engines []sim.StateID
}

// NewFileLogs reads the files that a FileLog wrote under dir.
func NewFileLogs(dir string, codecs *sim.Codecs) (*FileLogs, error) {
	engines, err := Engines(dir)
	if err != nil {
		return nil, err
	}
	return &FileLogs{dir: dir, codecs: codecs, engines: engines}, nil
}

// Engines returns the engines that have a log, in the order of their IDs.
func (fileLogs *FileLogs) Engines() []sim.StateID { return fileLogs.engines }

// Last returns the ID of the last frame of the log of the engine, which is its last tick.
func (fileLogs *FileLogs) Last(engine sim.StateID) (uint64, error) {
	return segmentlog.LastFrameID(EngineDir(fileLogs.dir, engine))
}

// Open returns a reader of the log of the engine from the tick from.
func (fileLogs *FileLogs) Open(engine sim.StateID, from uint64) (Source, error) {
	r, err := ReadFileLog(fileLogs.dir, engine, from, fileLogs.codecs)
	if err != nil {
		return nil, err
	}
	return r, nil // a *FileLogReader is a Source and a Seeded
}

// engineDirs returns the directories under dir that are the log of an engine: a name, a dash and
// the number of the state, as the log names them. The engine is the one that the meta of the
// first segment says, which is what tells two engines of different types with the same number
// apart. A directory with no segment is not the log of an engine.
func engineDirs(dir string) (map[sim.StateID]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[sim.StateID]string{}
	for _, e := range entries {
		dash := strings.LastIndexByte(e.Name(), '-')
		if !e.IsDir() || dash <= 0 {
			continue
		}
		info, ok := firstSegmentInfo(filepath.Join(dir, e.Name()))
		if !ok || e.Name() != engineDirName(info.Engine) {
			continue
		}
		out[info.Engine] = e.Name()
	}
	return out, nil
}

// firstSegmentInfo is what the meta of the first segment of a log says.
func firstSegmentInfo(logDir string) (segmentInfo, bool) {
	r, err := segmentlog.OpenReader(logDir, 0)
	if err != nil {
		return segmentInfo{}, false
	}
	defer r.Close()
	if !r.Next() {
		return segmentInfo{}, false
	}
	info, err := parseSegmentMeta(r.Meta())
	return info, err == nil
}
