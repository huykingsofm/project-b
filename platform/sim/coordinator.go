package sim

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// CoordinatorStateType is the type of the state of the coordinator engine, the last of the types.
const CoordinatorStateType StateType = math.MaxUint8

// CoordinatorStateID is the ID of the state of the coordinator engine, which every cluster has
// once: the engines read the configuration from the copy it publishes.
var CoordinatorStateID = NewStateID(CoordinatorStateType, 1)

// The IDs of the command and the action of the coordinator engine: the last of each register,
// as its state is the last of the types, so the game's own numbers, which count up from 1, never
// meet them.
const (
	UpdateConfigCommandID CommandID = math.MaxUint32
	UpdateConfigActionID  ActionID  = math.MaxUint32
	CreateEngineCommandID CommandID = math.MaxUint32 - 1
	CreateEngineActionID  ActionID  = math.MaxUint32 - 1
	RetireEngineCommandID CommandID = math.MaxUint32 - 2
	RetireEngineActionID  ActionID  = math.MaxUint32 - 2
)

func init() { MapStateTypeToName(CoordinatorStateType, "coordinator") }

// ConfigOverride sets one variable: its name and the text of its JSON value.
type ConfigOverride struct {
	Name string
	Text string
}

// CoordinatorState is the state of the coordinator engine: its tick, and the snapshot of the
// configuration, which holds the text of every variable that was set. The snapshot never changes,
// so a copy of the state shares it with the state it was made from.
type CoordinatorState struct {
	tick uint64
	snap *config.Snapshot
}

// NewCoordinatorState makes the state of the configuration that the snapshot is.
func NewCoordinatorState(snap *config.Snapshot) *CoordinatorState {
	return &CoordinatorState{snap: snap}
}

// DecodeCoordinatorState reads what Encode wrote. It returns an error for bytes that are cut, or
// texts that no snapshot can be made of.
func DecodeCoordinatorState(reader *binary.Reader, _ codec.Version) (*CoordinatorState, error) {
	tick := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	snap, err := config.DecodeSnapshot(reader)
	if err != nil {
		return nil, fmt.Errorf("the snapshot of the configuration: %w", err)
	}
	return &CoordinatorState{tick: tick, snap: snap}, nil
}

// Type is the type of the state.
func (*CoordinatorState) Type() StateType { return CoordinatorStateType }

// Tick is the tick that the state is at.
func (coordinatorState *CoordinatorState) Tick() uint64 { return coordinatorState.tick }

// AdvanceTick takes the state to the next tick.
func (coordinatorState *CoordinatorState) AdvanceTick() { coordinatorState.tick++ }

// Clone returns a copy that shares nothing that can be changed with the state: the snapshot is
// shared, because it never changes.
func (coordinatorState *CoordinatorState) Clone() State {
	return &CoordinatorState{tick: coordinatorState.tick, snap: coordinatorState.snap}
}

// TakeEvents returns none: the configuration says nothing to the clients.
func (*CoordinatorState) TakeEvents() []Event { return nil }

// Snapshot is the configuration, as a snapshot that no one changes: the only way to read it.
func (coordinatorState *CoordinatorState) Snapshot() config.ReadOnlySnapshot {
	return coordinatorState.snap
}

// ApplyConfigChange sets the variables of set to the text of their value (see
// config.Snapshot.Apply). It returns an error, and changes nothing, when a value is wrong or a
// fixed variable would change.
func (coordinatorState *CoordinatorState) ApplyConfigChange(set []ConfigOverride) error {
	texts := make(map[string]string, len(set))
	for _, o := range set {
		texts[o.Name] = o.Text
	}
	snap, err := coordinatorState.snap.Apply(texts)
	if err != nil {
		return fmt.Errorf("the configuration is refused: %w", err)
	}
	coordinatorState.snap = snap
	return nil
}

// Encode writes the state: its tick and its snapshot.
func (coordinatorState *CoordinatorState) Encode(writer *binary.Writer) error {
	writer.Uvarint(coordinatorState.tick)
	coordinatorState.snap.Encode(writer)
	return nil
}

// Hash is the hash of the data of the state.
func (coordinatorState *CoordinatorState) Hash() uint64 {
	h := NewHasher()
	h.U64(coordinatorState.tick)
	for name, text := range coordinatorState.snap.Texts() {
		h.String(name)
		h.String(text)
	}
	return h.Sum()
}

// HandleDirective takes the response of the cluster to a request of the coordinator engine, which
// an admin asked for by a command. The engine that was made is found in the cluster; a request that
// was refused is logged, for the admin to see.
func (coordinatorState *CoordinatorState) HandleDirective(
	_ *Context, _ *ActionRegistry[*CoordinatorState], response DirectiveResponse,
) {
	if response.Failure != "" {
		logging.Error(
			"the cluster refused a request of the coordinator engine",
			"kind", response.Kind, "engine", response.Engine, "failure", response.Failure,
		)
	}
}

var _ State = (*CoordinatorState)(nil)

// UpdateConfigCommand is what a config service sends the coordinator engine when the
// configuration changed: the variables that now have another value, with the text of it.
type UpdateConfigCommand struct {
	Set []ConfigOverride
}

// NewUpdateConfigCommand makes the command that takes the configuration current has to the wanted
// one: the variables of wanted that have another value, set to their text. It says false, with no
// command, when no variable would change.
func NewUpdateConfigCommand(
	current config.ReadOnlySnapshot, wanted *config.Snapshot,
) (UpdateConfigCommand, bool) {
	texts := maps.Collect(wanted.Texts())
	var c UpdateConfigCommand
	for _, name := range wanted.Diff(current) {
		c.Set = append(c.Set, ConfigOverride{Name: name, Text: texts[name]})
	}
	return c, len(c.Set) > 0
}

func decodeUpdateConfigCommand(reader *binary.Reader, _ codec.Version) (UpdateConfigCommand,
	error) {
	set, err := decodeChange(reader)
	return UpdateConfigCommand{Set: set}, err
}

func (UpdateConfigCommand) ID() CommandID { return UpdateConfigCommandID }

// Encode writes the fields of the command.
func (updateConfigCommand UpdateConfigCommand) Encode(writer *binary.Writer) error {
	encodeChange(writer, updateConfigCommand.Set)
	return nil
}

// Translate makes the action that does what the command says.
func (updateConfigCommand UpdateConfigCommand) Translate() []Action[*CoordinatorState] {
	return []Action[*CoordinatorState]{UpdateConfigAction{Set: updateConfigCommand.Set}}
}

// UpdateConfigAction sets the variables of Set (see CoordinatorState.ApplyConfigChange). An action
// does not fail: a change that the configuration refuses is logged and changes nothing.
type UpdateConfigAction struct {
	Set []ConfigOverride
}

func decodeUpdateConfigAction(reader *binary.Reader, _ codec.Version) (UpdateConfigAction, error) {
	set, err := decodeChange(reader)
	return UpdateConfigAction{Set: set}, err
}

func (UpdateConfigAction) ID() ActionID { return UpdateConfigActionID }

func (UpdateConfigAction) Priority() int16 { return 0 }

func (UpdateConfigAction) Actor() any { return nil }

// Clone returns a copy that shares neither list with the action.
func (updateConfigAction UpdateConfigAction) Clone() Action[*CoordinatorState] {
	return UpdateConfigAction{Set: slices.Clone(updateConfigAction.Set)}
}

// Apply changes the configuration.
func (updateConfigAction UpdateConfigAction) Apply(
	_ *Context, coordinatorState *CoordinatorState, _ *ActionRegistry[*CoordinatorState],
	_ *Plan[*CoordinatorState],
) {
	if err := coordinatorState.ApplyConfigChange(updateConfigAction.Set); err != nil {
		logging.Warn("the coordinator engine refused a change", "err", err)
	}
}

// Encode writes the fields of the action.
func (updateConfigAction UpdateConfigAction) Encode(writer *binary.Writer) {
	encodeChange(writer, updateConfigAction.Set)
}

// CreateEngineAction asks the cluster for an engine of the state, which runs the actions at its
// tick 2: the cluster gives it its ID. The coordinator engine is the only engine that is not made
// by another, so this is how an admin starts the engines that nothing else starts.
type CreateEngineAction struct {
	State State
	Start []BaseAction
	Tag   []byte
}

func decodeCreateEngineAction(
	codecs *Codecs, reader *binary.Reader, version codec.Version,
) (CreateEngineAction, error) {
	a := CreateEngineAction{Tag: copyOf(reader.Bytes())}
	if err := reader.Err(); err != nil {
		return CreateEngineAction{}, err
	}
	var err error
	if a.State, err = codecs.DecodeState(reader, version); err != nil {
		return CreateEngineAction{}, err
	}
	n := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return CreateEngineAction{}, err
	}
	if n > uint64(reader.Left()) { // an action takes at least one byte
		return CreateEngineAction{}, fmt.Errorf("%w: %d start actions", binary.ErrShort, n)
	}
	for range n {
		start, err := codecs.DecodeAction(reader, version)
		if err != nil {
			return CreateEngineAction{}, err
		}
		a.Start = append(a.Start, start)
	}
	return a, reader.Err()
}

func (CreateEngineAction) ID() ActionID { return CreateEngineActionID }

func (CreateEngineAction) Priority() int16 { return 0 }

func (CreateEngineAction) Actor() any { return nil }

// Clone returns the action itself: Apply copies the state the engine is made from.
func (createEngineAction CreateEngineAction) Clone() Action[*CoordinatorState] {
	return createEngineAction
}

// Apply puts the request for the engine in the registry.
func (createEngineAction CreateEngineAction) Apply(
	_ *Context, _ *CoordinatorState, actionRegistry *ActionRegistry[*CoordinatorState],
	_ *Plan[*CoordinatorState],
) {
	if createEngineAction.State == nil {
		logging.Error("the coordinator engine was asked for an engine with no state")
		return
	}
	actionRegistry.RequestCreateEngineOf(createEngineAction.Tag, createEngineAction.State,
		createEngineAction.Start)
}

// Encode writes the tag and the engine: not its ID, which EncodeAction writes first.
func (createEngineAction CreateEngineAction) Encode(writer *binary.Writer) {
	writer.Bytes(createEngineAction.Tag)
	if err := EncodeState(writer, createEngineAction.State); err != nil {
		logging.Error("an action that asks for an engine could not be written", "err", err)
		return
	}
	writer.Uvarint(uint64(len(createEngineAction.Start)))
	for _, start := range createEngineAction.Start {
		if err := EncodeAction(writer, start); err != nil {
			logging.Error("an action that asks for an engine could not be written", "err", err)
			return
		}
	}
}

// RetireEngineAction asks the cluster to end the engine with the ID. The coordinator engine is
// never ended: every engine reads the configuration from it.
type RetireEngineAction struct{ Target StateID }

func decodeRetireEngineAction(reader *binary.Reader, _ codec.Version) (RetireEngineAction, error) {
	return RetireEngineAction{Target: reader.Uint[StateID]()}, reader.Err()
}

func (RetireEngineAction) ID() ActionID { return RetireEngineActionID }

func (RetireEngineAction) Priority() int16 { return 0 }

func (RetireEngineAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (retireEngineAction RetireEngineAction) Clone() Action[*CoordinatorState] {
	return retireEngineAction
}

// Apply puts the request to end the engine in the registry.
func (retireEngineAction RetireEngineAction) Apply(
	_ *Context, _ *CoordinatorState, actionRegistry *ActionRegistry[*CoordinatorState],
	_ *Plan[*CoordinatorState],
) {
	actionRegistry.RequestRetireEngine(retireEngineAction.Target, nil)
}

// Encode writes the ID of the engine.
func (retireEngineAction RetireEngineAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(retireEngineAction.Target))
}

// CreateEngineCommand is what the code that runs the cluster sends the coordinator engine to have
// an engine made: the same as CreateEngineAction, from outside.
type CreateEngineCommand struct {
	State State
	Start []BaseAction
	Tag   []byte
}

func decodeCreateEngineCommand(
	codecs *Codecs, reader *binary.Reader, version codec.Version,
) (CreateEngineCommand, error) {
	a, err := decodeCreateEngineAction(codecs, reader, version)
	return CreateEngineCommand(a), err
}

func (CreateEngineCommand) ID() CommandID { return CreateEngineCommandID }

// Encode writes the tag and the engine.
func (createEngineCommand CreateEngineCommand) Encode(writer *binary.Writer) error {
	CreateEngineAction(createEngineCommand).Encode(writer)
	return nil
}

// Translate makes the action that asks for the engine.
func (createEngineCommand CreateEngineCommand) Translate() []Action[*CoordinatorState] {
	return []Action[*CoordinatorState]{CreateEngineAction(createEngineCommand)}
}

// RetireEngineCommand is what the code that runs the cluster sends the coordinator engine to have
// an engine ended.
type RetireEngineCommand struct{ Target StateID }

func decodeRetireEngineCommand(reader *binary.Reader, _ codec.Version) (RetireEngineCommand,
	error) {
	return RetireEngineCommand{Target: reader.Uint[StateID]()}, reader.Err()
}

func (RetireEngineCommand) ID() CommandID { return RetireEngineCommandID }

// Encode writes the ID of the engine.
func (retireEngineCommand RetireEngineCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(retireEngineCommand.Target))
	return nil
}

// Translate makes the action that asks for the engine to end.
func (retireEngineCommand RetireEngineCommand) Translate() []Action[*CoordinatorState] {
	return []Action[*CoordinatorState]{RetireEngineAction(retireEngineCommand)}
}

// encodeChange writes what an action and a command of the configuration both hold.
func encodeChange(writer *binary.Writer, set []ConfigOverride) {
	writer.Uvarint(uint64(len(set)))
	for _, o := range set {
		writer.String(o.Name)
		writer.String(o.Text)
	}
}

// decodeChange reads what encodeChange wrote.
func decodeChange(reader *binary.Reader) ([]ConfigOverride, error) {
	var set []ConfigOverride
	n := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if n > uint64(reader.Left()) { // an override takes at least two bytes
		return nil, fmt.Errorf("%w: %d overrides", binary.ErrShort, n)
	}
	for range n {
		set = append(set, ConfigOverride{Name: reader.String(), Text: reader.String()})
	}
	return set, reader.Err()
}
