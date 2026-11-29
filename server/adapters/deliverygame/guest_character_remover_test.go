package deliverygame_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// enterCharacterWithPlayer puts a character that a person plays in the world, through the zone.
func enterCharacterWithPlayer(
	t *testing.T, w theWorld, id state.CharacterID, player state.PlayerID, zone sim.StateID,
) {
	t.Helper()
	character := testkit.NewCharacter(id, "guest", 100, 1000, 0)
	character.SetPlayerID(player)
	testkit.EnterCharacter(t, w.cluster, zone, character)
}

// characterIDsIn is the characters that stand in the zonelayer, as it published them.
func characterIDsIn(w theWorld, zoneLayer sim.StateID) []state.CharacterID {
	layer, ok := w.store.LatestCopy(zoneLayer).(*zonelayerstate.State)
	if !ok {
		return nil
	}
	return slices.Clone(layer.CharacterIDs())
}

// waitUntilSettled runs the engines and lets the hub and the commands it gave catch up, a few
// times.
func waitUntilSettled(t *testing.T, w theWorld) {
	t.Helper()
	for range 4 {
		testkit.Steps(t, w.cluster, 2)
		w.hub.WaitUntilCaughtUp()
	}
}

func attachConnection(t *testing.T, w theWorld, claims ...delivery.ClaimKey) *delivery.Connection {
	t.Helper()
	c := w.hub.Open()
	if err := w.hub.Takeover(c, claims); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestACharacterStaysWhenANewerConnectionTakesItsClaimsFromTheOlderOne(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	enterCharacterWithPlayer(t, w, 1, 31, testkit.Zone1)
	w.hub.WaitUntilCaughtUp()
	claims := []delivery.ClaimKey{
		deliverygame.PlayerClaimKey(31), deliverygame.CharacterClaimKey(1),
	}
	older := attachConnection(t, w, claims...)

	newer := attachConnection(t, w, claims...)
	waitUntilSettled(t, w)

	if older.Err() != delivery.ErrReplaced {
		t.Fatalf("the older connection was closed with %v, want ErrReplaced", older.Err())
	}
	if got := characterIDsIn(w, testkit.Layer1); !slices.Equal(got, []state.CharacterID{1}) {
		t.Fatalf("the zonelayer holds %v, want the character 1: the claims were never free", got)
	}
	w.hub.Close(newer)
	waitUntilSettled(t, w)
	if got := characterIDsIn(w, testkit.Layer1); len(got) != 0 {
		t.Fatalf("the zonelayer holds %v after the last connection closed, want none", got)
	}
}

func TestAGuestIsTakenOutOfTheWorldWhenItsConnectionCloses(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	enterCharacterWithPlayer(t, w, 1, 31, testkit.Zone1)
	enterCharacterWithPlayer(t, w, 2, 32, testkit.Zone1)
	w.hub.WaitUntilCaughtUp()
	first := attachConnection(
		t, w, deliverygame.PlayerClaimKey(31), deliverygame.CharacterClaimKey(1),
	)
	attachConnection(t, w, deliverygame.PlayerClaimKey(32), deliverygame.CharacterClaimKey(2))

	w.hub.Close(first)
	waitUntilSettled(t, w)

	if got := characterIDsIn(w, testkit.Layer1); !slices.Equal(got, []state.CharacterID{2}) {
		t.Fatalf("the zonelayer holds %v, want the character 2 alone", got)
	}
	if got := w.directory.TagsOfCharacter(1).All(); len(got) != 0 {
		t.Fatalf("the directory still places the character that left: %v", got)
	}
}

func TestACharacterThatNoPersonPlaysStaysWhenItsConnectionCloses(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	enterCharacterWithPlayer(t, w, 1, 0, testkit.Zone1)
	w.hub.WaitUntilCaughtUp()
	c := attachConnection(t, w, deliverygame.CharacterClaimKey(1))

	w.hub.Close(c)
	waitUntilSettled(t, w)

	if got := characterIDsIn(w, testkit.Layer1); !slices.Equal(got, []state.CharacterID{1}) {
		t.Fatalf("the zonelayer holds %v, want the character 1 to stay", got)
	}
}

func TestAGuestWhoseConnectionClosesWhileItTakesAnExitIsTakenOutOfTheZonelayerItArrivesIn(
	t *testing.T,
) {
	w := aWorldWhoseEventsGoToAHub(t)
	enterCharacterWithPlayer(t, w, 1, 31, testkit.Zone1)
	w.cluster.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterMoveCommand{CharacterID: 1, Dir: state.East, Ticks: 8},
	)
	testkit.Steps(t, w.cluster, 12)
	w.hub.WaitUntilCaughtUp()
	c := attachConnection(t, w, deliverygame.PlayerClaimKey(31), deliverygame.CharacterClaimKey(1))

	// the exit is asked for, then the connection closes, and only after that the zonelayer takes
	// the character out: the hub still places it in the zonelayer it is leaving
	w.cluster.ZoneLayer(testkit.Layer1).SendCommand(command.ZoneLayerCharacterExitToCommand{
		CharacterID: 1, ExitEntityID: testkit.EastExit,
	})
	w.hub.Close(c)
	w.hub.WaitUntilCaughtUp()
	waitUntilSettled(t, w)

	for _, zoneLayer := range []sim.StateID{testkit.Layer1, testkit.Layer3} {
		if got := characterIDsIn(w, zoneLayer); len(got) != 0 {
			t.Fatalf("the zonelayer %v still holds %v", zoneLayer, got)
		}
	}
}

func TestTheServerStartsByTakingOutEveryCharacterThatAPersonPlays(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	enterCharacterWithPlayer(t, w, 1, 31, testkit.Zone1)
	enterCharacterWithPlayer(t, w, 2, 0, testkit.Zone1)
	enterCharacterWithPlayer(t, w, 3, 32, testkit.Zone1)

	read := deliverygame.NewCharacterDirectory()
	playedCharacterIDsByZoneLayer := read.LoadFromCopies(
		w.store, []sim.StateID{testkit.Layer1, testkit.Layer2},
	)
	var ids []state.CharacterID
	for _, inLayer := range playedCharacterIDsByZoneLayer {
		ids = append(ids, inLayer...)
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []state.CharacterID{1, 3}) {
		t.Fatalf(
			"the characters that a person plays are %v, want 1 and 3",
			playedCharacterIDsByZoneLayer,
		)
	}
	w.remover.RemovePlayedCharacters(playedCharacterIDsByZoneLayer)
	waitUntilSettled(t, w)

	var left []state.CharacterID
	for _, zoneLayer := range []sim.StateID{testkit.Layer1, testkit.Layer2} {
		left = append(left, characterIDsIn(w, zoneLayer)...)
	}
	if !slices.Equal(left, []state.CharacterID{2}) {
		t.Fatalf("the zonelayers hold %v, want the character 2 that nobody plays", left)
	}
}
