package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerSpiritualQiGrantShareAction is the spiritual qi that the zone gave the zonelayer, shared
// among the characters that absorb when it comes, each by its enlightenment and rounded down, the
// rest going to the first of them. A grant that finds none that absorbs is dropped.
type ZoneLayerSpiritualQiGrantShareAction struct {
	Amount uint32
}

// decodeZoneLayerSpiritualQiGrantShareAction reads what Encode wrote.
func decodeZoneLayerSpiritualQiGrantShareAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerSpiritualQiGrantShareAction, error) {
	action := ZoneLayerSpiritualQiGrantShareAction{Amount: reader.Uint[uint32]()}
	return action, reader.Err()
}

func (action ZoneLayerSpiritualQiGrantShareAction) ID() sim.ActionID {
	return ZoneLayerSpiritualQiGrantShareActionID
}

func (action ZoneLayerSpiritualQiGrantShareAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerSpiritualQiGrantShareAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerSpiritualQiGrantShareAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply gives each absorber its part.
func (action ZoneLayerSpiritualQiGrantShareAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	absorbers := absorbersOf(zoneLayerState, registry.Config(), context.Tick)
	var total uint64
	for _, absorbing := range absorbers {
		total += uint64(absorbing.enlightenment)
	}
	shares := make([]uint32, len(absorbers))
	var given uint64
	for index, absorbing := range absorbers {
		shares[index] = uint32(uint64(action.Amount) * uint64(absorbing.enlightenment) / total)
		given += uint64(shares[index])
	}
	if len(shares) > 0 {
		shares[0] += action.Amount - uint32(given)
	}
	for index, absorbing := range absorbers {
		raiseCharacterProgress(
			zoneLayerState, absorbing.characterID, shares[index], 0, registry.Config(),
		)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerSpiritualQiGrantShareAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.Amount))
}
