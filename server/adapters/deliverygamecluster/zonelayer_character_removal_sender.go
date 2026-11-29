// Package deliverygamecluster gives the game of the delivery what it asks of the cluster of the
// game: commands for the zonelayers.
package deliverygamecluster

import (
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

var _ deliverygame.CharacterRemovalSender = (*ZoneLayerCharacterRemovalSender)(nil)

// ZoneLayerCharacterRemovalSender asks the zonelayers of a cluster to take characters out of the
// world. The cluster is made with the hub that the sender is for, so the sender is made first and
// is given the cluster when it exists (SetCluster), before anything runs.
type ZoneLayerCharacterRemovalSender struct {
	cluster *cluster.Cluster
}

// NewZoneLayerCharacterRemovalSender makes a sender that has no cluster yet.
func NewZoneLayerCharacterRemovalSender() *ZoneLayerCharacterRemovalSender {
	return &ZoneLayerCharacterRemovalSender{}
}

// SetCluster gives the sender the cluster whose zonelayers it sends to. It is called once, before
// the cluster runs.
func (z *ZoneLayerCharacterRemovalSender) SetCluster(c *cluster.Cluster) { z.cluster = c }

// SendRemoval gives the zonelayer the command to take the characters out of the world. It says
// false when there is no such zonelayer in the cluster, or its queue of commands is full.
func (z *ZoneLayerCharacterRemovalSender) SendRemoval(
	zoneLayer sim.StateID, characterIDs []state.CharacterID,
) bool {
	if z.cluster == nil {
		return false
	}
	engine, ok := z.cluster.FindOfType[*zonelayerstate.State](zoneLayer)
	if !ok {
		return false
	}
	return engine.SendCommand(command.ZoneLayerCharactersRemoveCommand{CharacterIDs: characterIDs})
}
