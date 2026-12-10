package onfail

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Compensate sends the message that undoes what the first one set going: where it goes, its actions
// and its own OnFail. The chain ends at a kind that holds no sim.
type Compensate struct{ With sim.Message }

func (Compensate) ID() sim.OnFailID { return CompensateID }

// Handle sends the message that undoes the first.
func (compensate Compensate) Handle(bouncer sim.Bouncer, _ sim.Message, _ sim.DeliveryFailure) {
	bouncer.Resend(compensate.With)
}

func (compensate Compensate) Nested() sim.Message { return compensate.With }

// Clone returns a copy that shares nothing with the kind.
func (compensate Compensate) Clone() sim.OnFail {
	if compensate.With == nil {
		return compensate
	}
	return Compensate{With: compensate.With.Clone()}
}

func (compensate Compensate) Encode(writer *binary.Writer) error {
	if compensate.With == nil {
		return sim.ErrNoCodec
	}
	return compensate.With.Encode(writer)
}

func decodeCompensate(
	reader *binary.Reader, version codec.Version, decodeMessage sim.MessageDecoder,
) (sim.OnFail, error) {
	m, err := decodeMessage(reader, version)
	return Compensate{With: m}, err
}
