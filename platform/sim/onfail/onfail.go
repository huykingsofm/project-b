// Package onfail holds the kinds of OnFail: what a message says to do when it could not be
// delivered. Each kind is a type that holds only what it needs, runs itself on the engine that sent
// the message through sim.Bouncer, and writes itself; its decoder is found by its ID (Decode).
// Each kind is in a file of its own.
package onfail

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/errs"
	"github.com/huykingsofm/project-b/shared/logging"
)

// The IDs of the kinds: the register. The numbers count up from 1 and 0 is no kind. A new kind
// takes the next number, at the end of the list, and a number is never changed or reused, because
// the event log writes it.
const (
	RetryID sim.OnFailID = iota + 1
	RedirectID
	CompensateID
	EscalateID
	DropID
)

// Register registers the kinds of OnFail with the codecs, so that a message that holds one can be
// read back.
func Register(codecs *sim.Codecs) error {
	return errs.Join(
		codecs.RegisterOnFail(Retry{}, decodeRetry),
		codecs.RegisterOnFail(Redirect{}, decodeRedirect),
		codecs.RegisterOnFail(Compensate{}, decodeCompensate),
		codecs.RegisterOnFail(Escalate{}, decodeEscalate),
		codecs.RegisterOnFail(Drop{}, decodeDrop),
	)
}

// resendable reports whether a message that is to be sent again may be: not while the engine stops,
// and not once it has been tried the most that it may. When it may not, it is dropped.
func resendable(bouncer sim.Bouncer, message sim.Message,
	deliveryFailure sim.DeliveryFailure) bool {
	if bouncer.Stopping() {
		bouncer.Drop()
		return false
	}
	if message.Attempts() >= bouncer.MaxAttempts() {
		logging.Warn(
			"message dropped: too many attempts",
			"from", message.Head().From, "dest", message.Dest(), "reason", deliveryFailure,
			"attempts", message.Attempts(),
			"max_attempts", bouncer.MaxAttempts(),
		)
		bouncer.Drop()
		return false
	}
	return true
}
