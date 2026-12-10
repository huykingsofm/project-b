package onfail

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Redirect sends the message to another engine.
type Redirect struct{ To sim.StateID }

func (Redirect) ID() sim.OnFailID { return RedirectID }

// Handle sends it, once more tried, to the other engine, unless the engine stops or the message was
// tried too often.
func (redirect Redirect) Handle(bouncer sim.Bouncer, message sim.Message,
	deliveryFailure sim.DeliveryFailure) {
	if resendable(bouncer, message, deliveryFailure) {
		bouncer.Resend(message.Redirected(redirect.To).Again())
	}
}

// Clone returns the kind itself: it holds only values.
func (redirect Redirect) Clone() sim.OnFail { return redirect }

func (redirect Redirect) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(redirect.To))
	return nil
}

func decodeRedirect(
	reader *binary.Reader, version codec.Version, _ sim.MessageDecoder,
) (sim.OnFail, error) {
	return Redirect{To: reader.Uint[sim.StateID]()}, reader.Err()
}
