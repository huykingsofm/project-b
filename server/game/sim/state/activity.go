package state

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// The reasons that an activity ends, which the clients are told.
const (
	// ActivityFinished is an activity that came to its end by itself.
	ActivityFinished ActivityEndReason = iota + 1
	// ActivityBroken is an activity that something else ended before its end: a walk, another
	// skill, the death of the character.
	ActivityBroken
)

// ActivityKindID names a kind of activity, the same for every activity of the kind and different
// for every kind. 0 is none. The register of the kinds, with their numbers, is in package action.
type ActivityKindID uint16

// ActivityEndReason is why an activity ended.
type ActivityEndReason uint8

// Activity is what a state needs of something that a character does that lasts (a walk, the
// charge of a skill, a channel): its kind, the tick at which it ends by itself, and to write and
// hash it. What it does, what breaks it and what its clients are told of it are the business of the
// package that defines it (package action), which the state knows nothing of (R1). An activity is
// a value (R13) that holds what it keeps while it runs, which may change while it runs.
type Activity interface {
	Kind() ActivityKindID
	// EndTick is the tick at which it ends by itself, 0 for none: its clients are told the
	// milliseconds that are left
	EndTick() uint64
	Clone() Activity
	// Encode writes the fields of the activity, not its kind: the state writes the kind first.
	Encode(w *binary.Writer)
	Hash(h *sim.Hasher)
}

// ActivityView is what a viewer is told of an activity that a character does: its number, the
// activity, which its kind and its detail are told from, how many milliseconds are left until it
// ends by itself (0 for none), and how many it has run.
type ActivityView struct {
	Number           uint64
	Activity         Activity
	MillisecondsLeft uint64
	MillisecondsRun  uint64
}

// ActivityViews are the activities that a character does, as a viewer is told them.
type ActivityViews []ActivityView

// Clone returns a copy that shares nothing with the views.
func (views ActivityViews) Clone() ActivityViews {
	copied := make(ActivityViews, len(views))
	for index, view := range views {
		copied[index] = view
		copied[index].Activity = view.Activity.Clone()
	}
	return copied
}

// ActivityDecoder reads the activity of the kind that the number names, of the data version given.
// It is given by the one that decodes a state, since only it knows the kinds of activity there
// are.
type ActivityDecoder interface {
	DecodeActivity(kind ActivityKindID, r *binary.Reader, version codec.Version) (Activity, error)
}
