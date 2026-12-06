// Package deliverygamecluster gives the game of the delivery what it asks of the cluster of the
// game: commands for the zonelayers and the hidden engine.
package deliverygamecluster

import (
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

var _ deliverygame.CharacterCommandSender = (*CharacterCommandSender)(nil)

// CharacterCommandSender asks the engines of a cluster to remove, hide and show characters. The
// cluster is made with the hub that the sender is for, so the sender is made first and is given
// the cluster when it exists (SetCluster), before anything runs.
type CharacterCommandSender struct {
	cluster *cluster.Cluster
}

// NewCharacterCommandSender makes a sender that has no cluster yet.
func NewCharacterCommandSender() *CharacterCommandSender { return &CharacterCommandSender{} }

// SetCluster gives the sender the cluster whose engines it sends to. It is called once, before the
// cluster runs.
func (s *CharacterCommandSender) SetCluster(c *cluster.Cluster) { s.cluster = c }

// SendRemoval gives the zonelayer the command to take the characters out of the world. It says
// false when there is no such zonelayer in the cluster, or its queue of commands is full.
func (s *CharacterCommandSender) SendRemoval(
	zoneLayer sim.StateID, characterIDs []state.CharacterID,
) bool {
	return s.sendToZoneLayer(
		zoneLayer, command.ZoneLayerCharactersRemoveCommand{CharacterIDs: characterIDs},
	)
}

// SendHide gives the zonelayer the command to take the character to the hidden engine. It says
// false when there is no such zonelayer in the cluster, or its queue of commands is full.
func (s *CharacterCommandSender) SendHide(
	zoneLayer sim.StateID, characterID state.CharacterID,
) bool {
	return s.sendToZoneLayer(
		zoneLayer, command.ZoneLayerCharacterHideCommand{CharacterID: characterID},
	)
}

// SendShow gives the hidden engine the command to bring the character back. It says false when the
// cluster has no hidden engine, or its queue of commands is full.
func (s *CharacterCommandSender) SendShow(characterID state.CharacterID) bool {
	return s.sendToHidden(command.HiddenCharacterShowCommand{CharacterID: characterID})
}

// SendHiddenRemoval gives the hidden engine the command to take the character out of the world.
// It says false when the cluster has no hidden engine, or its queue of commands is full.
func (s *CharacterCommandSender) SendHiddenRemoval(characterID state.CharacterID) bool {
	return s.sendToHidden(command.HiddenCharacterRemoveCommand{CharacterID: characterID})
}

func (s *CharacterCommandSender) sendToHidden(c sim.Command[*hiddenstate.State]) bool {
	if s.cluster == nil {
		return false
	}
	engines := s.cluster.AllOfType[*hiddenstate.State]()
	if len(engines) == 0 {
		return false
	}
	return engines[0].SendCommand(c)
}

func (s *CharacterCommandSender) sendToZoneLayer(
	zoneLayer sim.StateID, c sim.Command[*zonelayerstate.State],
) bool {
	if s.cluster == nil {
		return false
	}
	engine, ok := s.cluster.FindOfType[*zonelayerstate.State](zoneLayer)
	if !ok {
		return false
	}
	return engine.SendCommand(c)
}
