package eventlog_test

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/errs"
)

// A toy state with a few actions and commands, for the tests of the log: no game is needed to write
// records and read them back.

// the toy state is of the type 0, so a plain number is the ID of a toy state
const toyType sim.StateType = 0

func init() { sim.MapStateTypeToName(toyType, "toy") }

type toyState struct{}

func (*toyState) Type() sim.StateType                  { return toyType }
func (*toyState) Tick() uint64                         { return 0 }
func (*toyState) AdvanceTick()                         {}
func (toyState *toyState) Clone() sim.State            { return toyState }
func (*toyState) Hash() uint64                         { return 0 }
func (*toyState) TakeEvents() []sim.Event              { return nil }
func (toyState *toyState) Encode(*binary.Writer) error { return nil }
func decodeToyState(reader *binary.Reader, _ codec.Version) (*toyState, error) {
	return &toyState{}, reader.Err()
}

type toyMoveAction struct {
	CharacterID uint64
	Dir         uint8
	Ticks       uint32
}

func (toyMoveAction) ID() sim.ActionID { return 60001 }
func (toyMoveAction) Priority() int16  { return 0 }
func (toyMoveAction) Actor() any       { return nil }
func (toyMoveAction) Apply(
	*sim.Context, *toyState, *sim.ActionRegistry[*toyState], *sim.Plan[*toyState],
) {
}
func (toyMoveAction toyMoveAction) Clone() sim.Action[*toyState] { return toyMoveAction }
func (toyMoveAction toyMoveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(toyMoveAction.CharacterID)
	writer.Uint8(toyMoveAction.Dir)
	writer.Uvarint(uint64(toyMoveAction.Ticks))
}
func decodeToyMoveAction(
	reader *binary.Reader, _ codec.Version,
) (toyMoveAction, error) {
	a := toyMoveAction{CharacterID: reader.Uvarint(), Dir: reader.Uint8(),
		Ticks: uint32(reader.Uvarint())}
	return a, reader.Err()
}

type toyChatAction struct {
	FromID uint64
	Text   string
}

func (toyChatAction) ID() sim.ActionID { return 60002 }
func (toyChatAction) Priority() int16  { return 0 }
func (toyChatAction) Actor() any       { return nil }
func (toyChatAction) Apply(
	*sim.Context, *toyState, *sim.ActionRegistry[*toyState], *sim.Plan[*toyState],
) {
}
func (toyChatAction toyChatAction) Clone() sim.Action[*toyState] { return toyChatAction }
func (toyChatAction toyChatAction) Encode(writer *binary.Writer) {
	writer.Uvarint(toyChatAction.FromID)
	writer.String(toyChatAction.Text)
}
func decodeToyChatAction(
	reader *binary.Reader, _ codec.Version,
) (toyChatAction, error) {
	a := toyChatAction{FromID: reader.Uvarint(), Text: reader.String()}
	return a, reader.Err()
}

type toyRegenAction struct{}

func (toyRegenAction) ID() sim.ActionID { return 60003 }
func (toyRegenAction) Priority() int16  { return 0 }
func (toyRegenAction) Actor() any       { return nil }
func (toyRegenAction) Apply(
	*sim.Context, *toyState, *sim.ActionRegistry[*toyState], *sim.Plan[*toyState],
) {
}
func (toyRegenAction toyRegenAction) Clone() sim.Action[*toyState] { return toyRegenAction }
func (toyRegenAction) Encode(*binary.Writer)                       {}
func decodeToyRegenAction(
	_ *binary.Reader, _ codec.Version,
) (toyRegenAction, error) {
	return toyRegenAction{}, nil
}

// toyMove, toyChat and toyEnter are the commands of the tests.
type toyMove struct {
	CharacterID uint64
	Dir         uint8
	Ticks       uint32
}

func (toyMove) ID() sim.CommandID { return 60001 }
func (toyMove toyMove) Encode(writer *binary.Writer) error {
	writer.Uvarint(toyMove.CharacterID)
	writer.Uint8(toyMove.Dir)
	writer.Uvarint(uint64(toyMove.Ticks))
	return nil
}
func (toyMove toyMove) Translate() []sim.Action[*toyState] {
	return []sim.Action[*toyState]{toyMoveAction{toyMove.CharacterID, toyMove.Dir, toyMove.Ticks}}
}
func decodeToyMove(reader *binary.Reader, _ codec.Version) (toyMove, error) {
	c := toyMove{CharacterID: reader.Uvarint(), Dir: reader.Uint8(),
		Ticks: uint32(reader.Uvarint())}
	return c, reader.Err()
}

type toyChat struct {
	FromID uint64
	Text   string
}

func (toyChat) ID() sim.CommandID { return 60002 }
func (toyChat toyChat) Encode(writer *binary.Writer) error {
	writer.Uvarint(toyChat.FromID)
	writer.String(toyChat.Text)
	return nil
}
func (toyChat toyChat) Translate() []sim.Action[*toyState] {
	return []sim.Action[*toyState]{toyChatAction{toyChat.FromID, toyChat.Text}}
}
func decodeToyChat(reader *binary.Reader, _ codec.Version) (toyChat, error) {
	c := toyChat{FromID: reader.Uvarint(), Text: reader.String()}
	return c, reader.Err()
}

type toyEnter struct {
	Name     string
	Cooldown uint64
}

func (toyEnter) ID() sim.CommandID { return 60003 }
func (toyEnter toyEnter) Encode(writer *binary.Writer) error {
	writer.String(toyEnter.Name)
	writer.Uvarint(toyEnter.Cooldown)
	return nil
}
func (toyEnter toyEnter) Translate() []sim.Action[*toyState] { return nil }
func decodeToyEnter(reader *binary.Reader, _ codec.Version) (toyEnter, error) {
	c := toyEnter{Name: reader.String(), Cooldown: reader.Uvarint()}
	return c, reader.Err()
}

func toyCodecs() *sim.Codecs {
	c := sim.NewCodecs()
	err := errs.Join(
		c.RegisterState(decodeToyState),
		c.RegisterAction(decodeToyMoveAction),
		c.RegisterAction(decodeToyChatAction),
		c.RegisterAction(decodeToyRegenAction),
		c.RegisterCommand(decodeToyMove),
		c.RegisterCommand(decodeToyChat),
		c.RegisterCommand(decodeToyEnter),
		onfail.Register(c),
	)
	if err != nil {
		panic(err)
	}
	return c
}
