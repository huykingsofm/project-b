// Package gatewaygamecluster gives the game of the gateway what it asks of the cluster of the
// game: commands for the world, the zones and the zonelayers.
package gatewaygamecluster

import (
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/gatewaygame"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

var _ gatewaygame.CommandSender = (*CommandSender)(nil)

// CommandSender sends commands to the engines of a cluster, those of the world, of a zone and of
// a zonelayer. The cluster is made with the hub that the gateway uses, so the sender is made first
// and is given the cluster when it exists (SetCluster), before anything runs.
type CommandSender struct {
	worldID sim.StateID
	cluster *cluster.Cluster
}

// NewCommandSender makes a sender for the world with the ID, and no cluster yet.
func NewCommandSender(worldID sim.StateID) *CommandSender {
	return &CommandSender{worldID: worldID}
}

// SetCluster gives the sender the cluster whose engines it sends to. It is called once, before the
// cluster runs.
func (s *CommandSender) SetCluster(c *cluster.Cluster) { s.cluster = c }

// SendToWorld gives the world a command.
func (s *CommandSender) SendToWorld(c sim.Command[*worldstate.State]) bool {
	return send(s.cluster, s.worldID, c)
}

// SendToZone gives the zone a command.
func (s *CommandSender) SendToZone(zone sim.StateID, c sim.Command[*zonestate.State]) bool {
	return send(s.cluster, zone, c)
}

// SendToZoneLayer gives the zonelayer a command.
func (s *CommandSender) SendToZoneLayer(
	zoneLayer sim.StateID, c sim.Command[*zonelayerstate.State],
) bool {
	return send(s.cluster, zoneLayer, c)
}

// send gives the engine of the state type S with the ID the command, and says false when the
// cluster is not set, the engine is not there, or its queue is full.
func send[S sim.State](c *cluster.Cluster, id sim.StateID, command sim.Command[S]) bool {
	if c == nil {
		return false
	}
	engine, ok := c.FindOfType[S](id)
	if !ok {
		return false
	}
	return engine.SendCommand(command)
}
