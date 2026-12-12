package onfail

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Drop forgets the message.
type Drop struct{}

func (Drop) ID() sim.OnFailID { return DropID }

// Handle forgets the message: it does nothing.
func (Drop) Handle(sim.Bouncer, sim.Message, sim.DeliveryFailure) {}

// Clone returns the kind itself: it holds only values.
func (drop Drop) Clone() sim.OnFail { return drop }

func (Drop) Encode(*binary.Writer) error { return nil }

func decodeDrop(
	*binary.Reader, codec.Version, sim.MessageDecoder,
) (sim.OnFail, error) {
	return Drop{}, nil
}
