package action

import (
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DecodeZoneState reads a zone state with the skills of this game: it is what the registry of the
// engines is given for the state of a zone.
func DecodeZoneState(reader *binary.Reader, version codec.Version) (*zonestate.State, error) {
	return zonestate.DecodeState(reader, version, SkillDecoder{})
}
