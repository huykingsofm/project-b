package testkit

import (
	"github.com/huykingsofm/project-b/platform/sim"
)

// registerFixtures registers the commands and the actions of the zonelayers that a test retires.
func registerFixtures(codecs *sim.Codecs) error {
	if err := codecs.RegisterCommand(decodeRetireLayerCommand); err != nil {
		return err
	}
	return codecs.RegisterAction(decodeRetireLayerAction)
}
