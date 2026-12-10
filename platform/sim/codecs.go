package sim

import (
	"bytes"
	"fmt"
	"math"

	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/errs"
)

// ActionDecoder, CommandDecoder, StateDecoder and OnFailDecoder read one kind of what the codecs
// register, of the data version given. The decoder of an OnFail that holds a message is given the
// function that reads one.
type (
	ActionDecoder  func(r *binary.Reader, version codec.Version) (BaseAction, error)
	CommandDecoder func(r *binary.Reader, version codec.Version) (BaseCommand, error)
	StateDecoder   func(r *binary.Reader, version codec.Version) (State, error)
	OnFailDecoder  func(
		r *binary.Reader, version codec.Version, nested MessageDecoder,
	) (OnFail, error)
	stateMessageDecoder func(
		to StateID, r *binary.Reader, version codec.Version, nested MessageDecoder,
	) (Message, error)
)

// maxNesting is how deep messages may go inside messages (a message whose OnFail holds a message).
const maxNesting = 8

// EncodeAction writes an action: its ID and its fields.
func EncodeAction(writer *binary.Writer, baseAction BaseAction) error {
	if baseAction == nil {
		return fmt.Errorf("%w: nil", ErrNoCodec)
	}
	e, ok := baseAction.(Encoder)
	if !ok {
		return fmt.Errorf("%w: %T has no Encode", ErrNoCodec, baseAction)
	}
	writer.Uvarint(uint64(baseAction.ID()))
	e.Encode(writer)
	return nil
}

// EncodeCommand writes a command: its ID and its fields. Nothing of a command that cannot be
// written is left in w.
func EncodeCommand(writer *binary.Writer, baseCommand BaseCommand) error {
	if baseCommand == nil {
		return fmt.Errorf("%w: nil command", ErrNoCodec)
	}
	start := len(writer.B)
	writer.Uvarint(uint64(baseCommand.ID()))
	if err := baseCommand.Encode(writer); err != nil {
		writer.B = writer.B[:start]
		return err
	}
	return nil
}

// EncodeState writes a state: its type and its fields.
func EncodeState(writer *binary.Writer, state State) error {
	if state == nil {
		return fmt.Errorf("%w: nil state", ErrNoCodec)
	}
	start := len(writer.B)
	writer.Uvarint(uint64(state.Type()))
	if err := state.Encode(writer); err != nil {
		writer.B = writer.B[:start]
		return err
	}
	return nil
}

// EncodeOnFail writes an OnFail: its ID and what it holds. Nothing of an OnFail that cannot be
// written is left in w.
func EncodeOnFail(writer *binary.Writer, onFail OnFail) error {
	if onFail == nil {
		return fmt.Errorf("%w: nil OnFail", ErrNoCodec)
	}
	start := len(writer.B)
	writer.Uvarint(uint64(onFail.ID()))
	if err := onFail.Encode(writer); err != nil {
		writer.B = writer.B[:start]
		return err
	}
	return nil
}

// EncodeMessage writes a message whole. A message whose OnFail holds a message that holds a message
// and so on deeper than DecodeMessage reads is refused: what is written must be readable.
func EncodeMessage(writer *binary.Writer, message Message) error {
	if message == nil {
		return fmt.Errorf("%w: nil message", ErrNoCodec)
	}
	if nesting(message) > maxNesting {
		return fmt.Errorf(
			"%w: messages inside messages go deeper than %d", binary.ErrBadValue, maxNesting,
		)
	}
	return message.Encode(writer)
}

// EncodeDirectiveRequest writes a request of an engine to its cluster: its number, its kind, its
// tag and what the kind needs (the state and the start actions of an engine to make, or the ID of
// the engine to retire). Nothing of a request that cannot be written is left in w.
func EncodeDirectiveRequest(writer *binary.Writer, directiveRequest DirectiveRequest) error {
	start := len(writer.B)
	writer.Uvarint(directiveRequest.ID)
	writer.Uvarint(directiveRequest.Tick)
	writer.Uvarint(uint64(directiveRequest.Kind))
	writer.Bytes(directiveRequest.Tag)
	writer.Uvarint(uint64(directiveRequest.Target))
	if directiveRequest.Kind == DirectiveCreateEngine {
		if err := EncodeState(writer, directiveRequest.State); err != nil {
			writer.B = writer.B[:start]
			return err
		}
		writer.Uvarint(uint64(len(directiveRequest.StartActions)))
		for _, a := range directiveRequest.StartActions {
			if err := EncodeAction(writer, a); err != nil {
				writer.B = writer.B[:start]
				return err
			}
		}
	}
	return nil
}

// EncodeDirectiveResponse writes the answer of a cluster to an engine.
func EncodeDirectiveResponse(writer *binary.Writer, directiveResponse DirectiveResponse) {
	writer.Uvarint(directiveResponse.ID)
	writer.Uvarint(uint64(directiveResponse.Kind))
	writer.Bytes(directiveResponse.Tag)
	writer.Uvarint(uint64(directiveResponse.Engine))
	writer.Uvarint(directiveResponse.Tick)
	writer.String(directiveResponse.Failure)
}

// DecodeDirectiveResponse reads what EncodeDirectiveResponse wrote.
func DecodeDirectiveResponse(reader *binary.Reader) (DirectiveResponse, error) {
	d := DirectiveResponse{
		ID: reader.Uvarint(), Kind: DirectiveKind(reader.Uvarint()), Tag: copyOf(reader.Bytes()),
	}
	d.Engine, d.Tick = reader.Uint[StateID](), reader.Uvarint()
	d.Failure = reader.String()
	return d, reader.Err()
}

// EncodeActions writes a list of actions: how many, and each. It returns an error, and the writer
// holds a partial list, when an action cannot be written.
func EncodeActions[S State](writer *binary.Writer, actions []Action[S]) error {
	writer.Uvarint(uint64(len(actions)))
	for _, a := range actions {
		if err := EncodeAction(writer, a); err != nil {
			return err
		}
	}
	return nil
}

// Codecs holds what is needed to read back what the engines write: the actions, the commands, the
// states and the kinds of OnFail of a game, each in a register of its own, and the readers of the
// messages of each type of state. Writing needs none of it, because everything that is written
// says what it is itself. The game fills it once (see RegisterAction and the others), the engines
// and the replay only read it.
type Codecs struct {
	Actions  *codec.Registry[ActionID, BaseAction, ActionDecoder]
	Commands *codec.Registry[CommandID, BaseCommand, CommandDecoder]
	States   *codec.Registry[StateType, State, StateDecoder]
	OnFails  *codec.Registry[OnFailID, OnFail, OnFailDecoder]
	messages map[StateType]stateMessageDecoder
}

// NewCodecs makes codecs that know what every cluster has, the coordinator engine, and nothing
// else: the game registers its own states, actions and commands in them.
func NewCodecs() *Codecs {
	c := &Codecs{
		Actions:  codec.New[ActionID, BaseAction, ActionDecoder](BaseAction.ID),
		Commands: codec.New[CommandID, BaseCommand, CommandDecoder](BaseCommand.ID),
		States:   codec.New[StateType, State, StateDecoder](State.Type),
		OnFails:  codec.New[OnFailID, OnFail, OnFailDecoder](OnFail.ID),
		messages: map[StateType]stateMessageDecoder{},
	}
	// the registers are empty, so this fails only when the numbers of the configuration meet others
	err := errs.Join(
		c.RegisterState(DecodeCoordinatorState),
		c.RegisterCommand(decodeUpdateConfigCommand),
		c.RegisterAction(decodeUpdateConfigAction),
		c.RegisterCommand(func(r *binary.Reader, v codec.Version) (CreateEngineCommand, error) {
			return decodeCreateEngineCommand(c, r, v)
		}),
		c.RegisterCommand(decodeRetireEngineCommand),
		c.RegisterAction(func(r *binary.Reader, v codec.Version) (CreateEngineAction, error) {
			return decodeCreateEngineAction(c, r, v)
		}),
		c.RegisterAction(decodeRetireEngineAction),
	)
	if err != nil {
		panic(fmt.Sprintf("the codecs of the configuration cannot be registered: %v", err))
	}
	return c
}

// RegisterState registers a type of state: decode reads it, and the type of state and its Go type
// are the ones of S. It also makes the messages for the states of this type readable, which carry
// actions of S. It is an error when the type or the Go type is already registered. The type of a
// state is a constant of its kind, so it is read from the zero value of S, which is not used for
// anything else.
func (codecs *Codecs) RegisterState[S State](
	decode func(r *binary.Reader, version codec.Version) (S, error),
) error {
	var prototype S
	err := codecs.States.Register(
		prototype,
		func(r *binary.Reader, version codec.Version) (State, error) {
			s, err := decode(r, version)
			if err != nil {
				return nil, err
			}
			return s, nil
		},
	)
	if err != nil {
		return err
	}
	codecs.messages[prototype.Type()] = codecs.decodeActionMessage[S]
	return nil
}

// RegisterAction registers an action A of the states of type S: decode reads it, and its ID and
// its Go type are the ones of A. It is an error when its ID or its Go type is already registered.
// The ID is read from the zero value of A, so the ID method of an action does not read its fields.
func (codecs *Codecs) RegisterAction[S State, A Action[S]](
	decode func(r *binary.Reader, version codec.Version) (A, error),
) error {
	var prototype A
	return codecs.Actions.Register(
		prototype,
		func(r *binary.Reader, version codec.Version) (BaseAction, error) {
			a, err := decode(r, version)
			if err != nil {
				return nil, err
			}
			return a, nil
		},
	)
}

// RegisterCommand registers a command C of the states of type S, as RegisterAction does an action.
func (codecs *Codecs) RegisterCommand[S State, C Command[S]](
	decode func(r *binary.Reader, version codec.Version) (C, error),
) error {
	var prototype C
	return codecs.Commands.Register(
		prototype,
		func(r *binary.Reader, version codec.Version) (BaseCommand, error) {
			cmd, err := decode(r, version)
			if err != nil {
				return nil, err
			}
			return cmd, nil
		},
	)
}

// RegisterOnFail registers a kind of OnFail. It is an error when its ID or its Go type is already
// registered.
func (codecs *Codecs) RegisterOnFail(prototype OnFail, decode OnFailDecoder) error {
	return codecs.OnFails.Register(prototype, decode)
}

// DecodeAction reads what EncodeAction wrote, of the data version given.
func (codecs *Codecs) DecodeAction(
	reader *binary.Reader, version codec.Version,
) (BaseAction, error) {
	code := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if code > math.MaxUint32 {
		return nil, fmt.Errorf("%w: action %d", ErrUnknownCode, code)
	}
	decode, ok := codecs.Actions.Lookup(ActionID(code))
	if !ok {
		return nil, fmt.Errorf("%w: action %d", ErrUnknownCode, code)
	}
	return decode(reader, version)
}

// DecodeCommand reads what EncodeCommand wrote, of the data version given. The command is of the
// type that was written, which a reader that knows the engine it is for asserts to a Command[S].
func (codecs *Codecs) DecodeCommand(
	reader *binary.Reader, version codec.Version,
) (BaseCommand, error) {
	code := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if code > math.MaxUint32 {
		return nil, fmt.Errorf("%w: command %d", ErrUnknownCode, code)
	}
	decode, ok := codecs.Commands.Lookup(CommandID(code))
	if !ok {
		return nil, fmt.Errorf("%w: command %d", ErrUnknownCode, code)
	}
	return decode(reader, version)
}

// DecodeState reads what EncodeState wrote, of the data version given.
func (codecs *Codecs) DecodeState(reader *binary.Reader, version codec.Version) (State, error) {
	code := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	return codecs.DecodeStateOfType(StateType(code), reader, version)
}

// DecodeStateOfType reads the fields of a state of the type, after its type was read.
func (codecs *Codecs) DecodeStateOfType(
	stateType StateType, reader *binary.Reader, version codec.Version,
) (State, error) {
	decode, ok := codecs.States.Lookup(stateType)
	if !ok {
		return nil, fmt.Errorf("%w: state type %d", ErrUnknownCode, stateType)
	}
	return decode(reader, version)
}

// DecodeMessage reads a message that EncodeMessage wrote, of the data version given.
func (codecs *Codecs) DecodeMessage(
	reader *binary.Reader, version codec.Version,
) (Message, error) {
	return codecs.decodeMessage(reader, version, 0)
}

// DecodeOnFail reads what EncodeOnFail wrote, of the data version given. A kind that holds a
// message reads it with nested, which may be nil for a reader that expects none.
func (codecs *Codecs) DecodeOnFail(
	reader *binary.Reader, version codec.Version, nested MessageDecoder,
) (OnFail, error) {
	return codecs.decodeOnFail(reader, version, nested)
}

// DecodeDirectiveRequest reads what EncodeDirectiveRequest wrote, of the data version given.
func (codecs *Codecs) DecodeDirectiveRequest(
	reader *binary.Reader, version codec.Version,
) (DirectiveRequest, error) {
	d := DirectiveRequest{ID: reader.Uvarint(), Tick: reader.Uvarint()}
	d.Kind, d.Tag = DirectiveKind(reader.Uvarint()), copyOf(reader.Bytes())
	d.Target = reader.Uint[StateID]()
	if err := reader.Err(); err != nil {
		return DirectiveRequest{}, err
	}
	if d.Kind == DirectiveCreateEngine {
		var err error
		if d.State, err = codecs.DecodeState(reader, version); err != nil {
			return DirectiveRequest{}, err
		}
		n := reader.Uvarint()
		if err := reader.Err(); err != nil {
			return DirectiveRequest{}, err
		}
		if n > uint64(reader.Left()) { // an action takes at least one byte
			return DirectiveRequest{}, fmt.Errorf("%w: %d start actions", binary.ErrShort, n)
		}
		for range n {
			a, err := codecs.DecodeAction(reader, version)
			if err != nil {
				return DirectiveRequest{}, err
			}
			d.StartActions = append(d.StartActions, a)
		}
	}
	return d, reader.Err()
}

// DecodeActions reads a list of actions of the states of type S, as EncodeActions wrote it. An
// action that is not an Action[S] is an error.
func (codecs *Codecs) DecodeActions[S State](
	reader *binary.Reader, version codec.Version,
) ([]Action[S], error) {
	n := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if n > uint64(reader.Left()) { // an action takes at least one byte
		return nil, fmt.Errorf("%w: %d actions", binary.ErrShort, n)
	}
	var out []Action[S] // nil, not empty, when there is none, as a list made in code has it
	for range n {
		decoded, err := codecs.DecodeAction(reader, version)
		if err != nil {
			return nil, err
		}
		a, ok := decoded.(Action[S])
		if !ok {
			return nil, fmt.Errorf(
				"%w: %T is not an action of the type of state %d",
				ErrUnknownCode, decoded, StateTypeOf[S](),
			)
		}
		out = append(out, a)
	}
	return out, nil
}

func (codecs *Codecs) decodeMessage(
	reader *binary.Reader, version codec.Version, depth int,
) (Message, error) {
	if depth > maxNesting {
		return nil, fmt.Errorf(
			"%w: messages inside messages go deeper than %d", binary.ErrBadValue, maxNesting,
		)
	}
	to := reader.Uint[StateID]()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	decode, ok := codecs.messages[to.Type()]
	if !ok {
		return nil, fmt.Errorf("%w: state type %d", ErrUnknownCode, to.Type())
	}
	return decode(to, reader, version, func(
		r *binary.Reader, version codec.Version,
	) (Message, error) {
		return codecs.decodeMessage(r, version, depth+1)
	})
}

// decodeActionMessage reads the rest of a message for states of type S, after its type.
func (codecs *Codecs) decodeActionMessage[S State](
	to StateID, reader *binary.Reader, version codec.Version, nested MessageDecoder,
) (Message, error) {
	header := DecodeHeader(reader)
	attempts := reader.Uint[uint8]()
	onFail, err := codecs.decodeOnFail(reader, version, nested)
	if err != nil {
		return nil, err
	}
	actions, err := codecs.DecodeActions[S](reader, version)
	if err != nil {
		return nil, err
	}
	m := newActionMessage(to, onFail, actions)
	m.Header = header
	m.attempts = int(attempts)
	return m, reader.Err()
}

func (codecs *Codecs) decodeOnFail(
	reader *binary.Reader, version codec.Version, nested MessageDecoder,
) (OnFail, error) {
	code := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	decode, ok := codecs.OnFails.Lookup(OnFailID(code))
	if !ok || code > 0xffff {
		return nil, fmt.Errorf("%w: OnFail %d", ErrUnknownCode, code)
	}
	return decode(reader, version, nested)
}

func nesting(message Message) int {
	if n, ok := message.OnFail().(NestedOnFail); ok && n.Nested() != nil {
		return 1 + nesting(n.Nested())
	}
	return 0
}

// copyOf is a copy of the bytes that shares nothing with the reader they were read from, and nil
// for none.
func copyOf(b []byte) []byte {
	if len(b) == 0 {
		return nil
	}
	return bytes.Clone(b)
}
