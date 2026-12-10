package replay_test

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/errs"
)

// A toy state with one action, for the tests of the recovery: no game is needed to write logs of
// engines that depend on one another and to read them back.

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

type toyAction struct{ N uint64 }

func (toyAction) ID() sim.ActionID { return 60001 }
func (toyAction) Priority() int16  { return 0 }
func (toyAction) Actor() any       { return nil }
func (toyAction) Apply(
	*sim.Context, *toyState, *sim.ActionRegistry[*toyState], *sim.Plan[*toyState],
) {
}
func (toyAction toyAction) Clone() sim.Action[*toyState] { return toyAction }
func (toyAction toyAction) Encode(writer *binary.Writer) { writer.Uvarint(toyAction.N) }
func decodeToyAction(reader *binary.Reader, _ codec.Version) (toyAction, error) {
	return toyAction{N: reader.Uvarint()}, reader.Err()
}

func toyCodecs() *sim.Codecs {
	c := sim.NewCodecs()
	err := errs.Join(
		c.RegisterState(decodeToyState),
		c.RegisterAction(decodeToyAction),
		onfail.Register(c),
	)
	if err != nil {
		panic(err)
	}
	return c
}

// aMessageFrom is a message that the engine from sent at its tick tick, with the number seq.
func aMessageFrom(from sim.StateID, seq, tick uint64) sim.Message {
	return sim.NewActionMessage[*toyState](3, onfail.Drop{}, toyAction{N: seq}).
		Stamp(sim.Header{From: from, Seq: seq, Tick: tick})
}
