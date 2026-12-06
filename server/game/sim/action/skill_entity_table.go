package action

import (
	"fmt"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// skillEntityDetailDecodersByID reads the detail of a thing of each skill that puts one in the
// world, by the number of the skill. A new kind of detail is a new entry (R0), in a file of its
// own.
var skillEntityDetailDecodersByID = map[state.SkillID]func(
	*binary.Reader, codec.Version,
) (state.SkillEntityDetail, error){
	DragonFlightSkillID: decodeDragonFlightEntityDetail,
}

// SkillEntityDetailDecoder reads the details of the things of the skills of this game: it is what
// a decode of the state of a zonelayer is given (state.SkillEntityDetailDecoder).
type SkillEntityDetailDecoder struct{}

// DecodeSkillEntityDetail reads the detail of a thing of the skill. It returns an error for a skill
// that puts no thing in the world, and for bytes that are cut.
func (SkillEntityDetailDecoder) DecodeSkillEntityDetail(
	skillID state.SkillID, reader *binary.Reader, version codec.Version,
) (state.SkillEntityDetail, error) {
	decode, known := skillEntityDetailDecodersByID[skillID]
	if !known {
		return nil, fmt.Errorf("action: the skill %d puts no thing in the world", skillID)
	}
	return decode(reader, version)
}
