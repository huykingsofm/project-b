package engine

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/logging"
)

// bouncerAt is the bouncer as the kinds of OnFail see it in a tick: with the configuration of the
// tick, which says how many times a message is tried.
type bouncerAt struct {
	*bouncer
	configuration config.ReadOnlySnapshot
}

// MaxAttempts is how many times a message is tried.
func (bouncerAt bouncerAt) MaxAttempts() int { return sim.MaxAttempts.Get(bouncerAt.configuration) }

var _ sim.Bouncer = bouncerAt{}

// bouncer is what a message that could not be delivered asks of the engine that sent it: the
// message says itself what a failed delivery means (its OnFail), and runs on the bouncer through
// the interface sim.Bouncer. A message that it is to send again is given to resend, which the
// engine sets to keep it with its unsettled messages, to be sent at the next flush.
type bouncer struct {
	resend   func(m sim.Message)
	stopping bool
	dropped  uint64
}

// Resend keeps a message to be sent at the next flush.
func (bouncer *bouncer) Resend(message sim.Message) { bouncer.resend(message) }

// Drop forgets a message and counts it.
func (bouncer *bouncer) Drop() { bouncer.dropped++ }

// Stopping reports whether the engine is stopping.
func (bouncer *bouncer) Stopping() bool { return bouncer.stopping }

// Stop makes the engine stopping: from now on nothing is sent again.
func (bouncer *bouncer) Stop() { bouncer.stopping = true }

// handle runs what the message says to do about the failure. A message with no OnFail is dropped
// and logged.
func (bouncer *bouncer) handle(configuration config.ReadOnlySnapshot, message sim.Message,
	deliveryFailure sim.DeliveryFailure) {
	onFail := message.OnFail()
	if onFail == nil {
		logging.Error(
			"message dropped: it says nothing of what a failed delivery means",
			"from", message.Head().From, "dest", message.Dest(), "reason", deliveryFailure,
		)
		bouncer.Drop()
		return
	}
	onFail.Handle(bouncerAt{bouncer, configuration}, message, deliveryFailure)
}
