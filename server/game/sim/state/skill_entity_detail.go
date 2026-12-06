package state

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SkillEntityDetail is what a thing that a skill puts in the world holds of its own (the line that
// a dragon flies on, how a ring grows: what the skill needs while it lasts and
// what its clients are told to draw it. There is one kind of detail for each skill, defined by the
// package that defines the skill (package action), which the state knows nothing of (R1). A detail
// is a value (R13): one that would hold a slice is given a Clone and the entities a Clone of their
// own.
type SkillEntityDetail interface {
	// Footprint is the rectangles that cover the thing when it is at the position: sight alone
	// reads it (FootprintOf), so it may cover a little more than the thing
	Footprint(at Vec) []Rect
	// Encode writes the fields of the detail: the entity writes its skill first.
	Encode(w *binary.Writer)
	Hash(h *sim.Hasher)
}

// SkillEntityDetailDecoder reads the detail of a thing of the skill, of the data version given.
// It is given by the one that decodes a state, since only it knows the kinds of skill there are.
type SkillEntityDetailDecoder interface {
	DecodeSkillEntityDetail(
		skillID SkillID, r *binary.Reader, version codec.Version,
	) (SkillEntityDetail, error)
}
