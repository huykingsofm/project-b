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

// join makes the world give the player a character, and returns its ID: the first is 1. A
// connection holds the player first, as one does when it has logged in: the world is not asked for
// a character of a player that nobody holds, and the connection is taken from it by the test that
// wants a connection of its own.
func join(t *testing.T, w theWorld, player state.PlayerID, name string) state.CharacterID {
	t.Helper()
	attachConnection(t, w, deliverygame.PlayerClaimKey(player))
	w.cluster.World.SendCommand(command.WorldPlayerJoinCommand{PlayerID: player, Name: name})
	testkit.Steps(t, w.cluster, 8)
	w.hub.WaitUntilCaughtUp()
	characterID, ok := w.directory.CharacterOfPlayer(player)
	if !ok {
		t.Fatalf("the world gave the player %d no character", player)
	}
	return characterID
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
	join(t, w, 31, "An")
	claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(31)}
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
	join(t, w, 31, "An")
	join(t, w, 32, "Binh")
	first := attachConnection(t, w, deliverygame.PlayerClaimKey(31))
	attachConnection(t, w, deliverygame.PlayerClaimKey(32))

	w.hub.Close(first)
	waitUntilSettled(t, w)

	if got := characterIDsIn(w, testkit.Layer1); !slices.Equal(got, []state.CharacterID{2}) {
		t.Fatalf("the zonelayer holds %v, want the character 2 alone", got)
	}
	if got := w.directory.TagsOfCharacter(1).All(); len(got) != 0 {
		t.Fatalf("the directory still places the character that left: %v", got)
	}
	if _, plays := w.directory.CharacterOfPlayer(31); plays {
		t.Fatal("the directory still says that the player 31 plays a character")
	}
}

func TestACharacterThatNoPersonPlaysStaysWhenAConnectionCloses(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	enterCharacterWithPlayer(t, w, 10, 0, testkit.Zone1)
	w.hub.WaitUntilCaughtUp()
	c := attachConnection(t, w, deliverygame.PlayerClaimKey(31))

	w.hub.Close(c)
	waitUntilSettled(t, w)

	if got := characterIDsIn(w, testkit.Layer1); !slices.Equal(got, []state.CharacterID{10}) {
		t.Fatalf("the zonelayer holds %v, want the character 10 to stay", got)
	}
}

func TestAGuestWhoseConnectionClosesWhileItTakesAnExitIsTakenOutOfTheZonelayerItArrivesIn(
	t *testing.T,
) {
	w := aWorldWhoseEventsGoToAHub(t)
	// a character that walks the 512 units to the exit within the steps below
	testkit.SetConfig(t, w.cluster, map[string]string{"player.stats.speed_per_second": "15"})
	testkit.Steps(t, w.cluster, 3)
	join(t, w, 31, "An")
	w.cluster.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterMoveToCommand{
			CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
		},
	)
	testkit.Steps(t, w.cluster, 40)
	w.hub.WaitUntilCaughtUp()
	c := attachConnection(t, w, deliverygame.PlayerClaimKey(31))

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

func TestAPlayerWhoseConnectionClosesBeforeTheWorldGivesItACharacterHasNoneInTheWorld(
	t *testing.T,
) {
	w := aWorldWhoseEventsGoToAHub(t)
	c := attachConnection(t, w, deliverygame.PlayerClaimKey(31))

	// the command is given, and the connection closes before the world has answered
	w.cluster.World.SendCommand(command.WorldPlayerJoinCommand{PlayerID: 31, Name: "An"})
	w.hub.Close(c)
	waitUntilSettled(t, w)

	for _, zoneLayer := range []sim.StateID{testkit.Layer1, testkit.Layer2} {
		if got := characterIDsIn(w, zoneLayer); len(got) != 0 {
			t.Fatalf("the zonelayer %v holds %v: the player had no connection when it joined",
				zoneLayer, got)
		}
	}
	if _, plays := w.directory.CharacterOfPlayer(31); plays {
		t.Fatal("the directory says that the player 31 still plays a character")
	}
}

func TestTheServerStartsByTakingOutEveryCharacterThatAPersonPlays(t *testing.T) {
	w := aWorldWhoseEventsGoToAHub(t)
	join(t, w, 31, "An")
	join(t, w, 32, "Binh")
	enterCharacterWithPlayer(t, w, 10, 0, testkit.Zone1)

	read := deliverygame.NewCharacterDirectory()
	playedCharacterIDsByZoneLayer := read.LoadFromCopies(
		w.store, testkit.World, []sim.StateID{testkit.Layer1, testkit.Layer2},
	)
	var ids []state.CharacterID
	for _, inLayer := range playedCharacterIDsByZoneLayer {
		ids = append(ids, inLayer...)
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []state.CharacterID{1, 2}) {
		t.Fatalf(
			"the characters that a person plays are %v, want 1 and 2",
			playedCharacterIDsByZoneLayer,
		)
	}
	w.remover.RemovePlayedCharacters(playedCharacterIDsByZoneLayer)
	waitUntilSettled(t, w)

	var left []state.CharacterID
	for _, zoneLayer := range []sim.StateID{testkit.Layer1, testkit.Layer2} {
		left = append(left, characterIDsIn(w, zoneLayer)...)
	}
	if !slices.Equal(left, []state.CharacterID{10}) {
		t.Fatalf("the zonelayers hold %v, want the character 10 that nobody plays", left)
	}
}
