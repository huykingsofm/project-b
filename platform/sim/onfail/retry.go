package onfail

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Retry sends the message again to the same address.
type Retry struct{}

func (Retry) ID() sim.OnFailID { return RetryID }

// Handle sends it again, unless the engine stops, the message was tried too often, or the engine
// it is for was retired, which sending it again would not change: it is dropped then, and it was
// asked once what to do.
func (Retry) Handle(bouncer sim.Bouncer, message sim.Message, deliveryFailure sim.DeliveryFailure) {
	if deliveryFailure == sim.DeliveryFailureRetired {
		bouncer.Drop()
		return
	}
	if resendable(bouncer, message, deliveryFailure) {
		bouncer.Resend(message.Again())
	}
}

// Clone returns the kind itself: it holds only values.
func (retry Retry) Clone() sim.OnFail { return retry }

func (Retry) Encode(*binary.Writer) error { return nil }

func decodeRetry(
	*binary.Reader, codec.Version, sim.MessageDecoder,
) (sim.OnFail, error) {
	return Retry{}, nil
}
