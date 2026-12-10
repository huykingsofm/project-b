package eventlog

import (
	"bytes"
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// The kinds of record. Each is the Kind of one type of Body.
const (
	KindInbound Kind = iota + 1
	KindCommand
	KindHash
	KindStableRead
	KindReturned
	KindRetired
	KindInit
	KindDirective
	KindStarted
)

// decoders is the table of the functions that read a body, by its kind. A test fails when a kind of
// the register has none.
var decoders = map[Kind]func(
	c *sim.Codecs, r *binary.Reader, version codec.Version,
) (Body, error){
	KindInbound:    decodeInbound,
	KindCommand:    decodeCommand,
	KindHash:       decodeHash,
	KindStableRead: decodeStableRead,
	KindReturned:   decodeReturned,
	KindRetired:    decodeRetired,
	KindInit:       decodeInit,
	KindDirective:  decodeDirective,
	KindStarted:    decodeStarted,
}

// SameMessage reports whether two messages are the same one, by what they are written as: that is
// what the log holds, and it does not tell a nil list from an empty one.
func SameMessage(message, b sim.Message) bool {
	var x, y binary.Writer
	if sim.EncodeMessage(&x, message) != nil || sim.EncodeMessage(&y, b) != nil {
		return false
	}
	return bytes.Equal(x.B, y.B)
}

// HashMessage is a number that depends on what a message is written as, so that a replay can keep
// that of each message it will compare later instead of the message. It is 0 for a message that
// cannot be written.
func HashMessage(message sim.Message) uint64 {
	var w binary.Writer
	if sim.EncodeMessage(&w, message) != nil {
		return 0
	}
	h := sim.NewHasher()
	h.Bytes(w.B)
	return h.Sum()
}

// Kind names a kind of record by a number: the register below. A new kind takes the next number, at
// the end of the list, and a number is never changed or reused, because the log writes it.
type Kind uint8

// Body is what a record holds besides the engine that made it and the tick it was made at. Each
// kind of record is a type of its own that holds only what it has, writes itself (Encode) and says
// whether another body is the same (Same); a function in this package reads it back, found by its
// kind.
type Body interface {
	Kind() Kind
	// Encode writes what the body holds, not its kind: encodeRecord writes the kind first.
	Encode(w *binary.Writer) error
	// Same reports whether the other body is of the same kind and says the same thing.
	Same(other Body) bool
}

// Record is one entry of a log: who recorded it, at which tick, and what.
type Record struct {
	Engine sim.StateID
	Tick   uint64
	Body   Body
}

// decodeRecord reads what encodeRecord wrote, of the data version given, for the log of an engine
// and a frame of a tick.
func decodeRecord(
	codecs *sim.Codecs, engine sim.StateID, version codec.Version, tick uint64, data []byte,
) (Record, error) {
	r := binary.NewReader(data)
	kind := Kind(r.Uint8())
	if err := r.Err(); err != nil {
		return Record{}, err
	}
	decode, ok := decoders[kind]
	if !ok {
		return Record{}, fmt.Errorf("the record kind %d is not one the event log writes", kind)
	}
	body, err := decode(codecs, r, version)
	if err != nil {
		return Record{}, err
	}
	if r.Left() != 0 {
		return Record{}, fmt.Errorf("%d bytes are left after the record", r.Left())
	}
	return Record{Engine: engine, Tick: tick, Body: body}, nil
}

// Dependency is what the record makes the engine depend on, or false when it makes it depend on
// nothing: a message depends on the tick at which its sender sent it, and a read of a copy of the
// state of another engine on the tick of the copy.
func (record Record) Dependency() (sim.StateDependency, bool) {
	if d, ok := record.Body.(Dependent); ok {
		return d.Dependency()
	}
	return sim.StateDependency{}, false
}

// Kind is the kind of the body of the record, or 0 when there is none.
func (record Record) Kind() Kind {
	if record.Body == nil {
		return 0
	}
	return record.Body.Kind()
}

// Dependent is what a body says when what an engine recorded makes it depend on another engine.
type Dependent interface {
	// Dependency is the engine and the tick that the body depends on, and false when it depends on
	// none.
	Dependency() (sim.StateDependency, bool)
}

// Inbound is a message that the engine took, whole.
type Inbound struct{ Message sim.Message }

func (inbound Inbound) Encode(writer *binary.Writer) error {
	return sim.EncodeMessage(writer, inbound.Message)
}

// Dependency is the sender of the message and the tick at which it sent it; a message that was not
// stamped has none.
func (inbound Inbound) Dependency() (sim.StateDependency, bool) {
	h := inbound.Message.Head()
	return sim.StateDependency{Source: h.From, Tick: h.Tick}, h.Tick > 0
}

func (inbound Inbound) Same(other Body) bool {
	o, ok := other.(Inbound)
	return ok && SameMessage(inbound.Message, o.Message)
}

func (Inbound) Kind() Kind { return KindInbound }

// Command is a command of a client that the engine took.
type Command struct{ Command sim.BaseCommand }

func (command Command) Encode(writer *binary.Writer) error {
	return sim.EncodeCommand(writer, command.Command)
}

func (command Command) Same(other Body) bool {
	o, ok := other.(Command)
	if !ok {
		return false
	}
	var x, y binary.Writer
	if sim.EncodeCommand(&x, command.Command) != nil || sim.EncodeCommand(&y, o.Command) != nil {
		return false
	}
	return bytes.Equal(x.B, y.B)
}

func (Command) Kind() Kind { return KindCommand }

// Hash is the hash of the state of the engine at the end of the tick.
type Hash struct{ Value uint64 }

func (hash Hash) Encode(writer *binary.Writer) error {
	writer.Fixed64(hash.Value)
	return nil
}

func (hash Hash) Same(other Body) bool { o, ok := other.(Hash); return ok && hash == o }

func (Hash) Kind() Kind { return KindHash }

// StableRead says which copy of the state of another engine the engine read first at the tick: the
// tick the copy was taken at, or 0 when there was none.
type StableRead struct {
	Source   sim.StateID
	CopyTick uint64
}

// Dependency is the engine that was read and the tick of the copy; a read that found no copy (a
// tick of 0) depends on nothing.
func (stableRead StableRead) Dependency() (sim.StateDependency, bool) {
	return sim.StateDependency{Source: stableRead.Source, Tick: stableRead.CopyTick},
		stableRead.CopyTick > 0
}

func (stableRead StableRead) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(stableRead.Source))
	writer.Uvarint(stableRead.CopyTick)
	return nil
}

func (stableRead StableRead) Same(other Body) bool {
	o, ok := other.(StableRead)
	return ok && stableRead == o
}

func (StableRead) Kind() Kind { return KindStableRead }

// Returned says that a message the engine sent came back undelivered, and why: the header of the
// message, and the reason.
type Returned struct {
	Header sim.Header
	Reason sim.DeliveryFailure
}

func (returned Returned) Encode(writer *binary.Writer) error {
	returned.Header.Encode(writer)
	writer.Uint8(uint8(returned.Reason))
	return nil
}

func (returned Returned) Same(other Body) bool {
	o, ok := other.(Returned)
	return ok && returned == o
}

func (Returned) Kind() Kind { return KindReturned }

// Retired says that the engine was retired for good: it is the only record of the last frame of
// its log, which comes after the last tick it ran. A log that ends with it is of an engine that
// does not go on. Its state ID is never given again. By is the engine that asked for it and ByTick
// the tick of that engine at which it asked; both are 0 when the engine asked for itself, since the
// tick at which it did is in its own log.
type Retired struct {
	By     sim.StateID
	ByTick uint64
}

func (Retired) Kind() Kind { return KindRetired }

func (retired Retired) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(retired.By))
	writer.Uvarint(retired.ByTick)
	return nil
}

// Dependency is the engine that asked for the engine to be retired and the tick at which it asked;
// an engine that asked for itself depends on none.
func (retired Retired) Dependency() (sim.StateDependency, bool) {
	return sim.StateDependency{Source: retired.By, Tick: retired.ByTick}, retired.By != 0 &&
		retired.ByTick > 0
}

func (retired Retired) Same(other Body) bool { o, ok := other.(Retired); return ok && retired == o }

// Init is the record of the tick 1 of the log of an engine that was made after the cluster began
// (the coordinator engine is the one that was not): the engine whose action asked for it, the tick
// of that engine at which it asked and the number of the request, and the engine as it was made, at
// tick 0, written as a checkpoint: the state, what it waits for, its random numbers and what it
// knows of its peers. A replay or a recovery makes the engine from it, as from a checkpoint at the
// tick 0. The engine depends on the tick at which the engine that asked made the request, so a
// recovery that loses it cuts the log of the engine too.
type Init struct {
	Creator     sim.StateID
	CreatorTick uint64
	// DirectiveID is the number that the engine that asked gave its request, so that a recovery
	// can tell whether the engine that asked still waits for the answer.
	DirectiveID uint64
	Snapshot    []byte
}

func (init Init) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(init.Creator))
	writer.Uvarint(init.CreatorTick)
	writer.Uvarint(init.DirectiveID)
	writer.Bytes(init.Snapshot)
	return nil
}

// Dependency is the engine that asked for the engine to be made and the tick at which it asked.
func (init Init) Dependency() (sim.StateDependency, bool) {
	return sim.StateDependency{Source: init.Creator, Tick: init.CreatorTick}, init.CreatorTick > 0
}

func (init Init) Same(other Body) bool {
	o, ok := other.(Init)
	return ok && init.Creator == o.Creator && init.CreatorTick == o.CreatorTick &&
		init.DirectiveID == o.DirectiveID && bytes.Equal(init.Snapshot, o.Snapshot)
}

func (Init) Kind() Kind { return KindInit }

// Started is the record of the tick 2 of the log of an engine that was made by a request: the
// engine that asked for it and the tick of that engine at which it took the response, which told
// it that the engine exists. The engine runs from this tick on, so it depends on that tick: a
// recovery that loses the tick cuts the engine back to Init, which it can be run on from.
type Started struct {
	Creator      sim.StateID
	ResponseTick uint64
}

func (started Started) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(started.Creator))
	writer.Uvarint(started.ResponseTick)
	return nil
}

// Dependency is the engine that asked for the engine to be made and the tick at which it took the
// response.
func (started Started) Dependency() (sim.StateDependency, bool) {
	return sim.StateDependency{Source: started.Creator, Tick: started.ResponseTick},
		started.ResponseTick > 0
}

func (started Started) Same(other Body) bool { o, ok := other.(Started); return ok && started == o }

func (Started) Kind() Kind { return KindStarted }

// Directive is the answer of the cluster to a request of the engine, at the tick the engine took
// it. It is not made again by a replay, so the log holds it, as it holds a command. The answer that
// an engine was made depends on the tick 1 of that engine, the record Init, and the answer that an
// engine was retired on the last tick of the retired engine, which holds Retired: the engine that
// took it is never ahead of what the other engine has on the disk.
type Directive struct{ Response sim.DirectiveResponse }

// Dependency is the engine that the response says was made or retired, and the tick of it that the
// response depends on; a response that failed depends on none.
func (directive Directive) Dependency() (sim.StateDependency, bool) {
	r := directive.Response
	if r.Engine == 0 || r.Failure != "" {
		return sim.StateDependency{}, false
	}
	switch r.Kind {
	case sim.DirectiveCreateEngine:
		return sim.StateDependency{Source: r.Engine, Tick: 1}, true
	case sim.DirectiveRetireEngine:
		return sim.StateDependency{Source: r.Engine, Tick: r.Tick}, r.Tick > 0
	}
	return sim.StateDependency{}, false
}

func (directive Directive) Encode(writer *binary.Writer) error {
	sim.EncodeDirectiveResponse(writer, directive.Response)
	return nil
}

func (directive Directive) Same(other Body) bool {
	o, ok := other.(Directive)
	return ok && directive.Response.ID == o.Response.ID &&
		directive.Response.Kind == o.Response.Kind &&
		bytes.Equal(directive.Response.Tag, o.Response.Tag) &&
		directive.Response.Engine == o.Response.Engine &&
		directive.Response.Tick == o.Response.Tick &&
		directive.Response.Failure == o.Response.Failure
}

func (Directive) Kind() Kind { return KindDirective }

func decodeInbound(
	codecs *sim.Codecs, reader *binary.Reader, version codec.Version,
) (Body, error) {
	m, err := codecs.DecodeMessage(reader, version)
	return Inbound{Message: m}, err
}

func decodeCommand(
	codecs *sim.Codecs, reader *binary.Reader, version codec.Version,
) (Body, error) {
	cmd, err := codecs.DecodeCommand(reader, version)
	return Command{Command: cmd}, err
}

func decodeHash(_ *sim.Codecs, reader *binary.Reader, _ codec.Version) (Body, error) {
	return Hash{Value: reader.Fixed64()}, reader.Err()
}

func decodeStableRead(_ *sim.Codecs, reader *binary.Reader, _ codec.Version) (Body, error) {
	return StableRead{Source: reader.Uint[sim.StateID](), CopyTick: reader.Uvarint()}, reader.Err()
}

func decodeReturned(_ *sim.Codecs, reader *binary.Reader, _ codec.Version) (Body, error) {
	header := sim.DecodeHeader(reader)
	return Returned{Header: header, Reason: sim.DeliveryFailure(reader.Uint8())}, reader.Err()
}

func decodeRetired(_ *sim.Codecs, reader *binary.Reader, _ codec.Version) (Body, error) {
	return Retired{By: reader.Uint[sim.StateID](), ByTick: reader.Uvarint()}, reader.Err()
}

func decodeInit(_ *sim.Codecs, reader *binary.Reader, _ codec.Version) (Body, error) {
	b := Init{
		Creator: reader.Uint[sim.StateID](), CreatorTick: reader.Uvarint(),
		DirectiveID: reader.Uvarint(),
		Snapshot:    bytes.Clone(reader.Bytes()), // not a view of the bytes of the frame
	}
	return b, reader.Err()
}

func decodeStarted(_ *sim.Codecs, reader *binary.Reader, _ codec.Version) (Body, error) {
	return Started{Creator: reader.Uint[sim.StateID](), ResponseTick: reader.Uvarint()},
		reader.Err()
}

func decodeDirective(_ *sim.Codecs, reader *binary.Reader, _ codec.Version) (Body, error) {
	d, err := sim.DecodeDirectiveResponse(reader)
	return Directive{Response: d}, err
}

// encodeRecord writes a record: its kind and then its body. The tick is the one of the frame the
// record is in, and the engine the one of the log it is written to.
func encodeRecord(writer *binary.Writer, body Body) error {
	if body == nil {
		return fmt.Errorf("the record has no body")
	}
	writer.Uint8(uint8(body.Kind()))
	return body.Encode(writer)
}
