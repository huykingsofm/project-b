package action

import (
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DecodeHiddenState reads the state of a hidden engine with the skills of this game: it is what the
// registry of the engines is given for the state of a hidden engine.
func DecodeHiddenState(reader *binary.Reader, version codec.Version) (*hiddenstate.State, error) {
	return hiddenstate.DecodeState(reader, version, SkillDecoder{})
}
