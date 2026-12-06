package action

import (
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DecodeZoneLayerState reads a zonelayer state with the skills and the activities of this game: it
// is what the registry of the engines is given for the state of a zonelayer.
func DecodeZoneLayerState(
	reader *binary.Reader, version codec.Version,
) (*zonelayerstate.State, error) {
	return zonelayerstate.DecodeState(
		reader, version, ActivityDecoder{}, SkillEntityDetailDecoder{},
	)
}
