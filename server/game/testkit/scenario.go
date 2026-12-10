package testkit

import (
	"maps"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ScenarioConfigDocument is the document of the configuration that the scenario sets: the overrides
// that stay in force, and its own.
func ScenarioConfigDocument(kept map[string]string) map[string]string {
	document := maps.Clone(kept)
	if document == nil {
		document = map[string]string{}
	}
	document["skills.normal_attack.cooldown_milliseconds"] = "5000"
	return document
}

// SetConfig gives the store of the cluster the values of a test world with the overrides on top:
// the text of the JSON value of each variable, by name. The cluster sends it to its coordinator
// engine at its next step, when a variable changes, and the configuration is the new one from the
// tick after the command is taken.
func SetConfig(t testing.TB, cluster *Cluster, document map[string]string) {
	t.Helper()
	if err := cluster.ConfigStore().Apply(ConfigDocumentWith(document)); err != nil {
		t.Fatal(err)
	}
}

// RunScenario runs a cluster through chat in each scope, a shield, an attack, a pickup, a run of
// movement, a new document of the config, a character that enters with its skills and one that
// crosses to another zone, long enough for every engine to record a hash.
func RunScenario(t testing.TB, cluster *Cluster, sender Sender) {
	t.Helper()
	RunScenarioKeeping(t, cluster, sender, nil)
}

// RunScenarioKeeping is RunScenario for a cluster whose configuration has overrides that stay in
// force when the scenario changes it: the change is to the whole document, so without them the
// variables they name go back to their defaults.
func RunScenarioKeeping(
	t testing.TB, cluster *Cluster, sender Sender, kept map[string]string,
) {
	t.Helper()
	an := NewCharacter(1, "An", 100, 1000, 0)
	cluster.Zone(Zone1).SendCommand(sender.Via(command.ZoneCharacterEnterCommand{Character: an}))
	Steps(t, cluster, 4)
	cluster.Zone(Zone1).SendCommand(
		sender.Via(command.ZoneCharacterEnterCommand{Character: NewCharacter(2, "Binh", 100, 1000,
			0)}),
	)
	Steps(t, cluster, 4)
	// The item reaches the ground the way a message puts it there, which the log records; a change
	// made on the state from outside the engine would be in no log, and no replay could make it.
	cluster.Env.Router.Deliver(sim.NewActionMessage[*zonelayerstate.State](
		Layer1, onfail.Drop{},
		action.ZoneLayerItemEntityAddAction{
			ItemID: 7, Count: 1, At: state.Vec{X: 100, Y: 170}, From: state.Vec{X: 100, Y: 170},
		},
	).Stamp(sim.Header{From: 99, Seq: 1}))
	Steps(t, cluster, 1)
	var itemID state.EntityID
	for _, id := range cluster.ZoneLayer(Layer1).State().EntityIDsOfKind(state.ItemKindID) {
		itemID = id
	}

	l := cluster.ZoneLayer(Layer1)
	cluster.World.SendCommand(
		sender.Via(command.WorldChatPrivateSendCommand{FromID: 10, ToID: 20, Text: "psst"}),
	)
	cluster.Zone(Zone1).SendCommand(sender.Via(command.ZoneChatSendCommand{FromID: 1,
		Text: "hello zone"}))
	l.SendCommand(sender.Via(command.ZoneLayerChatSendCommand{FromID: 1, Text: "hello"}))
	l.SendCommand(
		sender.Via(command.ZoneLayerCharacterShieldGrantCommand{CharacterID: 2, Duration: 100}),
	)
	l.SendCommand(
		sender.Via(command.ZoneLayerCharacterSkillCastCommand{
			CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
		}),
	)
	l.SendCommand(
		sender.Via(command.ZoneLayerCharacterItemPickupCommand{CharacterID: 1,
			ItemEntityID: itemID}),
	)
	Steps(t, cluster, 6)
	// a new document of the config: the engines record that they read it
	SetConfig(t, cluster, ScenarioConfigDocument(kept))
	l.SendCommand(
		sender.Via(command.ZoneLayerCharacterMoveToCommand{
			CharacterID: 1, Points: []state.Vec{EastExitPoint},
		}),
	)
	Steps(t, cluster, 40)
	l.SendCommand(
		sender.Via(command.ZoneLayerCharacterExitToCommand{CharacterID: 1, ExitEntityID: EastExit}),
	)
	Steps(t, cluster, 60) // the zone it went to records a hash too
}

// Sender gives the commands of a scenario to the engines as they are, or after they were written to
// bytes and read back: what a command that came from a client is.
type Sender struct {
	T         testing.TB
	RoundTrip bool
	Codecs    *sim.Codecs // reads the commands back, when RoundTrip is set
}

func (sender Sender) Via[C sim.BaseCommand](c C) C {
	if !sender.RoundTrip {
		return c
	}
	var w binary.Writer
	if err := sim.EncodeCommand(&w, c); err != nil {
		sender.T.Fatal(err)
	}
	got, err := sender.Codecs.DecodeCommand(binary.NewReader(w.B), 1)
	if err != nil {
		sender.T.Fatal(err)
	}
	return got.(C)
}
