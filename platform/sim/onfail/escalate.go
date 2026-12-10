package onfail

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Escalate gives the message to the engine at the address to decide.
type Escalate struct{ To sim.StateID }

func (Escalate) ID() sim.OnFailID { return EscalateID }

// Handle gives it to the other engine, once more tried, unless the engine stops or the message was
// tried too often: two engines that escalate to each other would send it back and forth for ever.
func (escalate Escalate) Handle(bouncer sim.Bouncer, message sim.Message,
	deliveryFailure sim.DeliveryFailure) {
	if resendable(bouncer, message, deliveryFailure) {
		bouncer.Resend(message.Redirected(escalate.To).Again())
	}
}

// Clone returns the kind itself: it holds only values.
func (escalate Escalate) Clone() sim.OnFail { return escalate }

func (escalate Escalate) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(escalate.To))
	return nil
}

func decodeEscalate(
	reader *binary.Reader, version codec.Version, _ sim.MessageDecoder,
) (sim.OnFail, error) {
	return Escalate{To: reader.Uint[sim.StateID]()}, reader.Err()
}
