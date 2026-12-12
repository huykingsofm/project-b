package game_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/runtime/cluster/stepping"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	zoneevent "github.com/huykingsofm/project-b/server/game/sim/state/zone/event"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// tile is the width of a tile in units; the map keeps it private, so a test that wants to name a
// place by its tile says it here.
const tile = 64

func TestEnteringTheWorldPutsTheCharacterInAZoneLayer(t *testing.T) {
	c, rec, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")

	if _, ok := c.ZoneLayer(testkit.Layer1).State().CharacterEntityByCharacterID(1); !ok {
		t.Fatal("the character has no body in zonelayer 1")
	}
	if n := rec.Count[zonelayerevent.CharacterEntered](); n != 1 {
		t.Fatalf("the zonelayer told %d characters entered, want 1", n)
	}
}

func TestAFullZoneLayerSendsTheNextCharacterToAnotherZoneLayer(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	testkit.Enter(t, c, testkit.Zone1, 2, "Binh")
	// zonelayer 1 holds two characters, so the third goes to zonelayer 2
	testkit.Enter(t, c, testkit.Zone1, 3, "Chi")
	if _, ok := c.ZoneLayer(testkit.Layer2).State().CharacterByID(3); !ok {
		t.Fatal("the third character is not in zonelayer 2")
	}
}

func TestANewMoveReplacesTheOneThatIsStillGoing(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	l := c.ZoneLayer(testkit.Layer1)

	l.SendCommand(
		command.ZoneLayerCharacterMoveToCommand{
			CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
		},
	)
	testkit.Steps(t, c, 2)
	// arrives while the first is going: the character goes there instead
	l.SendCommand(command.ZoneLayerCharacterMoveToCommand{
		CharacterID: 1, Points: []state.Vec{testkit.Zone1SouthPoint},
	})
	testkit.Steps(t, c, 12)

	end, _ := l.State().CharacterEntityByCharacterID(1)
	if end.Position() != testkit.Zone1SouthPoint {
		t.Fatalf("position = %+v, want %+v", end.Position(), testkit.Zone1SouthPoint)
	}
}

func TestChatInEachScope(t *testing.T) {
	c, rec, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")

	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerChatSendCommand{FromID: 1, Text: "zonelayer"},
	)
	testkit.Steps(t, c, 3)
	if n := rec.Count[zonelayerevent.ChatMessageSent](); n != 1 {
		t.Fatalf("a zonelayer message was heard by %d zonelayers, want 1", n)
	}
	if n := rec.Count[zoneevent.ChatMessageSent](); n != 0 {
		t.Fatalf("a zonelayer message reached the zone %d times", n)
	}

	c.Zone(testkit.Zone1).SendCommand(command.ZoneChatSendCommand{FromID: 1, Text: "zone"})
	testkit.Steps(t, c, 3)
	if n := rec.Count[zoneevent.ChatMessageSent](); n != 1 {
		t.Fatalf("the zone recorded %d messages, want 1", n)
	}
	// the first, and one for each of the two zonelayers of zone 1
	if n := rec.Count[zonelayerevent.ChatMessageSent](); n != 3 {
		t.Fatalf("zonelayer messages heard = %d, want 3", n)
	}

	c.World.SendCommand(command.WorldChatPrivateSendCommand{FromID: 10, ToID: 20, Text: "private"})
	testkit.Steps(t, c, 3)
	if n := rec.Count[worldevent.PrivateChatMessageSent](); n != 1 {
		t.Fatalf("the world recorded %d private messages, want 1", n)
	}
	if n := rec.Count[zonelayerevent.ChatMessageSent](); n != 3 {
		t.Fatalf("a private message reached a zonelayer: %d zonelayer messages", n)
	}
}

func TestAPlayerThatJoinsHasACharacterInAZonelayerAndTheWorldForgetsItWhenItLeaves(
	t *testing.T,
) {
	c, rec, _ := testkit.NewWorld(t, 1, 0)
	layer := c.ZoneLayer(testkit.Layer1)

	create := command.WorldPlayerCharacterCreateCommand{
		PlayerID: 5, Name: "An", LookID: 1, StartZone: 1,
	}
	testkit.EnterPlayers(t, c, create)
	testkit.Steps(t, c, 8)

	character, ok := layer.State().CharacterByID(1)
	if !ok || character.Name() != "An" || character.PlayerID() != 5 {
		t.Fatalf("the character 1 is %+v, %v in the zonelayer; want An, played by 5", character, ok)
	}
	if n := rec.Count[worldevent.PlayerCharacterCreated](); n != 1 {
		t.Fatalf("the player was told %d times of its character, want 1", n)
	}

	c.World.SendCommand(create)
	c.World.SendCommand(command.WorldPlayerJoinCommand{PlayerID: 5, CharacterID: 1})
	testkit.Steps(t, c, 8)
	told, held := rec.Count[worldevent.PlayerCharacterCreated](), layer.State().CharacterCount()
	if told != 1 || held != 1 {
		t.Fatalf("after creating and joining again: %d tellings and %d characters, want 1 and 1",
			told, held)
	}

	layer.SendCommand(
		command.ZoneLayerCharactersRemoveCommand{CharacterIDs: []state.CharacterID{1}},
	)
	testkit.Steps(t, c, 8)
	if n := rec.Count[worldevent.PlayerLeft](); n != 1 {
		t.Fatalf("the player was told %d times that it left, want 1", n)
	}
	if _, joined := c.World.State().CharacterOfPlayer(5); joined {
		t.Fatal("the world still has a character for the player")
	}
}

func TestNormalAttackCooldownAndShield(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	testkit.Enter(t, c, testkit.Zone1, 2, "Binh")
	l := c.ZoneLayer(testkit.Layer1)
	health := func(characterID state.CharacterID) int32 {
		ch, _ := l.State().CharacterByID(characterID)
		return ch.Health()
	}

	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 3)
	if health(2) != 99 {
		t.Fatalf("health after a hit = %d, want 99", health(2))
	}

	// The attack is on its cooldown: the second one does nothing.
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 2)
	if health(2) != 99 {
		t.Fatalf("an attack in the cooldown did something: health %d", health(2))
	}

	// After the cooldown the attack lands again.
	testkit.Steps(t, c, 16)
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 3)
	if health(2) != 98 {
		t.Fatalf("the attack after the cooldown did not land: health %d, want 98", health(2))
	}

	// A shield stands in the plan, runs before the damage lands, and blocks the first one only.
	l.SendCommand(command.ZoneLayerCharacterShieldGrantCommand{CharacterID: 2, Duration: 1000})
	testkit.Steps(t, c, 16)
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 3)
	if health(2) != 98 {
		t.Fatalf("a shield did not block a hit: health %d", health(2))
	}
	testkit.Steps(t, c, 16)
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 3)
	if health(2) != 97 {
		t.Fatalf("the shield blocked a second hit: health %d, want 97", health(2))
	}
}

func TestAnAttackOutOfRangeIsToldAsAMissAndOneInRangeAsAHitThatBeginsTheCooldown(t *testing.T) {
	c, rec, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	testkit.Enter(t, c, testkit.Zone1, 2, "Binh")
	l := c.ZoneLayer(testkit.Layer1)
	health := func() int32 {
		ch, _ := l.State().CharacterByID(2)
		return ch.Health()
	}
	attacks := func() (told []zonelayerevent.AttackStarted) {
		for _, call := range rec.Calls() {
			for _, e := range call.Events {
				if started, ok := e.(zonelayerevent.AttackStarted); ok {
					told = append(told, started)
				}
			}
		}
		return told
	}
	cooldowns := func() (told []zonelayerevent.CharacterSkillCooldownStarted) {
		for _, call := range rec.Calls() {
			for _, e := range call.Events {
				if started, ok := e.(zonelayerevent.CharacterSkillCooldownStarted); ok &&
					started.CharacterID == 1 && started.SkillID == action.NormalAttackSkillID {
					told = append(told, started)
				}
			}
		}
		return told
	}

	// Binh goes 128 units south of An: out of the range of a tile
	l.SendCommand(command.ZoneLayerCharacterMoveToCommand{
		CharacterID: 2, Points: []state.Vec{testkit.Zone1SouthPoint},
	})
	testkit.Steps(t, c, 10)
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 3)
	missed := attacks()
	if health() != 100 || len(missed) != 1 || missed[0].Hit || len(cooldowns()) != 0 {
		t.Fatalf("an attack out of range: health %d, told %+v, want a miss with no cooldown",
			health(), missed)
	}

	// An goes up to 38 units from Binh: in range, and the miss did not cost a cooldown
	l.SendCommand(command.ZoneLayerCharacterMoveToCommand{
		CharacterID: 1, Points: []state.Vec{{X: 96, Y: 250}},
	})
	testkit.Steps(t, c, 10)
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 3)
	told := attacks()
	if health() != 99 || len(told) != 2 || !told[1].Hit ||
		len(cooldowns()) != 1 || cooldowns()[0].Milliseconds == 0 {
		t.Fatalf("an attack in range: health %d, told %+v, want a hit that begins the cooldown",
			health(), told)
	}
	an, _ := l.State().CharacterEntityByCharacterID(1)
	if an.Facing() != 4 {
		t.Fatalf("the attacker looks %d, want south (4), toward the target", an.Facing())
	}

	// an attack in the cooldown is not told: nothing of it happens
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 3)
	if len(attacks()) != 2 || health() != 99 {
		t.Fatalf("an attack in the cooldown was told or hurt: %d told, health %d",
			len(attacks()), health())
	}
}

func TestAnAttackReplacesTheMoveThatTheCharacterIsOn(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	testkit.Enter(t, c, testkit.Zone1, 2, "Binh")
	l := c.ZoneLayer(testkit.Layer1)

	l.SendCommand(
		command.ZoneLayerCharacterMoveToCommand{
			CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
		},
	)
	testkit.Steps(t, c, 2)
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
	})
	testkit.Steps(t, c, 12)

	an, _ := l.State().CharacterEntityByCharacterID(1)
	if an.Position().X >= testkit.EastExitPoint.X-63 {
		t.Fatalf("the character went on to %+v after it attacked", an.Position())
	}
}

func TestAttackOnATargetThatIsNotThereDoesNothing(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	l := c.ZoneLayer(testkit.Layer1)
	l.SendCommand(command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 9,
	})
	testkit.Steps(t, c, 3)
	if ch, _ := l.State().CharacterByID(1); ch.Health() != 100 {
		t.Fatalf("an attack on nobody changed health to %d", ch.Health())
	}
}

func TestAKilledCharacterStaysDead(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	testkit.EnterCharacter(t, c, testkit.Zone1, testkit.NewCharacter(2, "Binh", 2, 1000, 0))
	for range 3 {
		c.ZoneLayer(testkit.Layer1).SendCommand(
			command.ZoneLayerCharacterSkillCastCommand{
				CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
			},
		)
		testkit.Steps(t, c, 8)
	}
	if ch, _ := c.ZoneLayer(testkit.Layer1).State().CharacterByID(2); ch.Health() != 0 {
		t.Fatalf("the target has %d health, want it dead", ch.Health())
	}
}

func TestAZoneLayerHealsEveryCharacterEveryPeriod(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 10)
	hurt := testkit.NewCharacter(1, "An", 100, 1000, 0)
	hurt.SetHealth(50)
	testkit.EnterCharacter(t, c, testkit.Zone1, hurt)
	before, _ := c.ZoneLayer(testkit.Layer1).State().CharacterByID(1)
	testkit.Steps(t, c, 100)
	after, _ := c.ZoneLayer(testkit.Layer1).State().CharacterByID(1)
	if after.Health() <= before.Health() || after.Health() > after.Stats().MaxHealth {
		t.Fatalf("health went from %d to %d, want it to rise", before.Health(), after.Health())
	}
}

func TestAnExitMovesTheCharacterAtOnceToAZoneLayerOfTheOtherZone(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.WalkToTheEastExit(t, c, 1)
	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterExitToCommand{CharacterID: 1, ExitEntityID: testkit.EastExit},
	)
	testkit.Steps(t, c, 4)

	if _, ok := c.ZoneLayer(testkit.Layer1).State().CharacterByID(1); ok {
		t.Fatal("the character is still in the zonelayer it left")
	}
	e, ok := c.ZoneLayer(testkit.Layer3).State().CharacterEntityByCharacterID(1)
	if !ok || e.Position() != (state.Vec{X: tile + tile/2, Y: 2*tile + tile/2}) {
		t.Fatalf("the character is not at the arrival point of zone 2: %+v, %v", e, ok)
	}
}

func TestAnExitDoesNothingWhenTheOtherZoneHasNoRoom(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone2, 9, "Full") // zone 2 takes one character, so it is now full
	testkit.WalkToTheEastExit(t, c, 1)
	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterExitToCommand{CharacterID: 1, ExitEntityID: testkit.EastExit},
	)
	testkit.Steps(t, c, 6)

	if _, ok := c.ZoneLayer(testkit.Layer1).State().CharacterByID(1); !ok {
		t.Fatal("the character left a zone that it had no room to go to")
	}
	if n := c.ZoneLayer(testkit.Layer3).State().CharacterCount(); n != 1 {
		t.Fatalf("zonelayer 3 holds %d characters, want only the one that was there", n)
	}
}

func TestAnExitToAZoneThatWasRemovedDoesNothing(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	stepping.RetireEngine(c.Cluster, testkit.Zone2)
	testkit.WalkToTheEastExit(t, c, 1)
	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterExitToCommand{CharacterID: 1, ExitEntityID: testkit.EastExit},
	)
	testkit.Steps(t, c, 6)

	if _, ok := c.ZoneLayer(testkit.Layer1).State().CharacterByID(1); !ok {
		t.Fatal("the character is lost")
	}
}

func TestACharacterWhoseEnterCannotBeDeliveredIsPutBackWhereItWas(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.WalkToTheEastExit(t, c, 1)
	// The zonelayer that the exit will choose goes away after it published how many characters it
	// holds, so the exit sees room and the message to it cannot be delivered.
	c.Env.Router.MarkRetired(testkit.Layer3)
	before, _ := c.ZoneLayer(testkit.Layer1).State().CharacterEntityByCharacterID(1)

	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterExitToCommand{CharacterID: 1, ExitEntityID: testkit.EastExit},
	)
	testkit.Steps(t, c, 10)

	after, ok := c.ZoneLayer(testkit.Layer1).State().CharacterEntityByCharacterID(1)
	if !ok || after.Position() != before.Position() {
		t.Fatalf(
			"the character was not put back where it was: %+v, %v (was %+v)",
			after, ok, before.Position(),
		)
	}
	if _, ok := c.ZoneLayer(testkit.Layer3).State().CharacterByID(1); ok {
		t.Fatal("the character is in the zonelayer that was gone")
	}
}

func TestAMessageThatCameBackIsRecordedWithItsHeaderAndReasonAtTheTickItWasSettled(
	t *testing.T,
) {
	c, _, j := testkit.NewWorld(t, 1, 0)
	testkit.WalkToTheEastExit(t, c, 1)
	// the zonelayer is gone: the router has no engine for it
	c.Env.Router.MarkRetired(testkit.Layer3)

	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterExitToCommand{CharacterID: 1, ExitEntityID: testkit.EastExit},
	)
	testkit.Steps(t, c, 10)

	var returned []eventlog.Record
	for _, r := range j.Records {
		if r.Kind() == eventlog.KindReturned {
			returned = append(returned, r)
		}
	}
	if len(returned) != 1 {
		t.Fatalf("%d records of a message that came back, want 1", len(returned))
	}
	got := returned[0]
	body := got.Body.(eventlog.Returned)
	layer := testkit.Layer1
	if got.Engine != layer || body.Header.From != layer ||
		body.Header.Seq == 0 || body.Reason != sim.DeliveryFailureRetired {
		t.Fatalf("the record is %+v, want zonelayer 1's own message, returned as retired", got)
	}
	var settledAt uint64
	for _, r := range j.Records {
		inbound, ok := r.Body.(eventlog.Inbound)
		if ok && r.Engine == testkit.Layer1 &&
			inbound.Message.Head().From == testkit.Layer1 && r.Tick > got.Tick {
			settledAt = r.Tick // the compensation, which is sent to itself, is taken after
		}
	}
	if settledAt == 0 {
		t.Fatal("the compensation that follows the return was not taken at a later tick")
	}
}

func TestASecondCopyOfAMessageIsDroppedAndAMessageWithNoNumberIsNeverACopy(t *testing.T) {
	c, _, j := testkit.NewWorld(t, 1, 0)
	layer := testkit.Layer1
	say := func(seq uint64) sim.Message {
		m := sim.NewActionMessage[*zonelayerstate.State](
			testkit.Layer1, onfail.Drop{}, action.ZoneLayerChatSendAction{FromID: 1, Text: "hi"},
		)
		return m.Stamp(sim.Header{From: testkit.Zone1, Seq: seq})
	}
	for _, seq := range []uint64{5, 5, 4, 6} { // a copy, a number that went back, and a new one
		if _, ok := c.Env.Router.Deliver(say(seq)); !ok {
			t.Fatal("the message was not delivered")
		}
	}
	testkit.Steps(t, c, 1)
	if got := c.ZoneLayer(testkit.Layer1).State().ChatMessageCount(); got != 2 {
		t.Fatalf("%d chat lines, want 2: the numbers 5 and 6, once each", got)
	}
	for range 2 { // no number: two messages, both taken
		c.Env.Router.Deliver(say(0))
	}
	testkit.Steps(t, c, 1)
	if got := c.ZoneLayer(testkit.Layer1).State().ChatMessageCount(); got != 4 {
		t.Fatalf("%d chat lines, want 4: the two with no number are not copies", got)
	}
	taken := 0
	for _, r := range j.Records {
		if r.Kind() == eventlog.KindInbound && r.Engine == layer {
			taken++
		}
	}
	if taken != 4 {
		t.Fatalf("%d messages recorded as taken by the zonelayer, want 4 (no copy)", taken)
	}
}

func TestEachActorRecordsTheHashOfItsStateAtEveryNthTickFromItsOwnStart(t *testing.T) {
	c, _, j := testkit.NewWorld(t, 1, 0)
	every5 := map[string]string{"eventlog.hash_every_ticks": "5"}
	testkit.SetConfig(t, c, every5)
	testkit.Steps(t, c, 22)
	ticks := map[sim.StateID][]uint64{}
	for _, r := range j.Records {
		if r.Kind() == eventlog.KindHash {
			ticks[r.Engine] = append(ticks[r.Engine], r.Tick)
		}
	}
	if len(ticks) == 0 {
		t.Fatal("no hash was recorded")
	}
	starts := map[uint64]bool{}
	for who, at := range ticks {
		for i := 1; i < len(at); i++ {
			if at[i]-at[i-1] != 5 {
				t.Fatalf("%v recorded at ticks %v, want every 5th", who, at)
			}
		}
		starts[at[0]%5] = true
	}
	if len(starts) < 2 {
		t.Fatal("every engine started its count at the same tick: the hashes make a peak")
	}
}

func TestTheSameInputsGiveTheSameEventLog(t *testing.T) {
	run := func() []eventlog.Record {
		c, _, j := testkit.NewWorld(t, 7, 0)
		testkit.Enter(t, c, testkit.Zone1, 1, "An")
		testkit.Enter(t, c, testkit.Zone1, 2, "Binh")
		c.ZoneLayer(testkit.Layer1).SendCommand(
			command.ZoneLayerCharacterMoveToCommand{
				CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
			},
		)
		c.ZoneLayer(testkit.Layer1).SendCommand(
			command.ZoneLayerCharacterSkillCastCommand{
				CharacterID: 2, SkillID: action.NormalAttackSkillID, TargetCharacterID: 1,
			},
		)
		c.Zone(testkit.Zone1).SendCommand(command.ZoneChatSendCommand{FromID: 1, Text: "hello"})
		testkit.Steps(t, c, 15)
		return j.Records
	}
	a, b := run(), run()
	if len(a) == 0 || !slices.EqualFunc(a, b, func(x, y eventlog.Record) bool {
		return x.Engine == y.Engine && x.Tick == y.Tick && x.Body.Same(y.Body)
	}) {
		t.Fatal("two runs of the same inputs recorded different event logs")
	}
}

func TestActorsRunOnTheirOwnGoroutinesWithoutWaitingForEachOther(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		if err := c.Run(ctx, time.Millisecond); err != nil {
			t.Error(err)
		}
		close(done)
	}()

	an := testkit.NewCharacter(1, "An", 100, 1000, 0)
	binh := testkit.NewCharacter(2, "Binh", 100, 1000, 0)
	c.Zone(testkit.Zone1).SendCommand(command.ZoneCharacterEnterCommand{Character: an})
	c.Zone(testkit.Zone2).SendCommand(command.ZoneCharacterEnterCommand{Character: binh})

	// Read only what the engines published: their own states belong to their goroutines.
	deadline := time.Now().Add(5 * time.Second)
	for {
		// a new view each time: it keeps what it reads
		view := c.Env.StableStore.View(testkit.Zone1, eventlog.NopLog{})
		if layerCount(view, testkit.Layer1) == 1 && layerCount(view, testkit.Layer3) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the characters did not enter the world")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
}

// heldIn is how many items of the kind the character holds in the zonelayer.
func heldIn(cluster *testkit.Cluster, characterID state.CharacterID, itemID state.ItemID) uint32 {
	character, _ := cluster.ZoneLayer(testkit.Layer1).State().CharacterByID(characterID)
	return character.Inventory().CountOf(itemID)
}

func TestAPickedUpItemLeavesTheGroundAndArrivesInTheInventoryOfTheCharacter(t *testing.T) {
	c, rec, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	itemID := c.ZoneLayer(testkit.Layer1).State().
		AddItemEntity(
			action.RabbitFurItemID, 2, state.Vec{X: 100, Y: 170}, state.Vec{X: 100, Y: 170}, 0,
		)

	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterItemPickupCommand{CharacterID: 1, ItemEntityID: itemID},
	)
	testkit.Steps(t, c, 4)

	if _, ok := c.ZoneLayer(testkit.Layer1).State().EntityByID(itemID); ok {
		t.Fatal("the item is still on the ground")
	}
	if got := heldIn(c, 1, action.RabbitFurItemID); got != 2 {
		t.Fatalf("the character has %d of the item, want 2", got)
	}
	if n := rec.Count[zonelayerevent.ItemDisappeared](); n != 1 {
		t.Fatalf("the zonelayer told %d items disappeared, want 1", n)
	}
	if n := rec.Count[zonelayerevent.CharacterInventorySlotChanged](); n != 1 {
		t.Fatalf("the zonelayer told %d slots changed, want 1", n)
	}
}

func TestTwoCharactersGoingForTheSameItemAtOnceOnlyOneGetsIt(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	testkit.Enter(t, c, testkit.Zone1, 2, "Binh")
	itemID := c.ZoneLayer(testkit.Layer1).State().
		AddItemEntity(
			action.SwordItemID, 1, state.Vec{X: 100, Y: 170}, state.Vec{X: 100, Y: 170}, 0,
		)

	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterItemPickupCommand{CharacterID: 1, ItemEntityID: itemID},
	)
	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterItemPickupCommand{CharacterID: 2, ItemEntityID: itemID},
	)
	testkit.Steps(t, c, 4)

	got := heldIn(c, 1, action.SwordItemID) + heldIn(c, 2, action.SwordItemID)
	if got != 1 {
		t.Fatalf("%d items were handed out for one item", got)
	}
}

func TestWhatDoesNotFitInTheInventoryStaysOnTheGroundUntilItsExpiryEnds(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	testkit.Enter(t, c, testkit.Zone1, 1, "An")
	layer := c.ZoneLayer(testkit.Layer1).State()
	// every slot but one is full of swords, which stack one to a slot
	layer.AddItemToCharacter(1, action.SwordItemID, 19, 1)
	at := state.Vec{X: 100, Y: 170}
	itemID := layer.AddItemEntity(action.RabbitFurItemID, 120, at, at, 20)

	c.ZoneLayer(testkit.Layer1).SendCommand(
		command.ZoneLayerCharacterItemPickupCommand{CharacterID: 1, ItemEntityID: itemID},
	)
	testkit.Steps(t, c, 6)

	if got := heldIn(c, 1, action.RabbitFurItemID); got != 99 {
		t.Fatalf("the character got %d furs, want the 99 that one slot holds", got)
	}
	items := func() (found []entity.ItemEntity) {
		for _, id := range layer.EntityIDsOfKind(state.ItemKindID) {
			item, _ := layer.ItemEntityByID(id)
			found = append(found, item)
		}
		return found
	}
	back := items()
	if len(back) != 1 || back[0].ItemID() != action.RabbitFurItemID || back[0].Count() != 21 ||
		back[0].Position() != at || back[0].Expiry() != 20 {
		t.Fatalf("on the ground: %+v, want the 21 furs left where they were, for 20 ticks", back)
	}
	testkit.Steps(t, c, 30)
	if got := items(); len(got) != 0 {
		t.Fatalf("on the ground: %+v, want the item removed when its expiry ended", got)
	}
}

func TestAnEngineDoesNotTakeANilCommand(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	l := c.ZoneLayer(testkit.Layer1)
	if c.World.SendCommand(nil) || c.Zone(testkit.Zone1).SendCommand(nil) || l.SendCommand(nil) {
		t.Fatal("an engine took a nil command")
	}
	testkit.Steps(t, c, 3) // and nothing in a tick breaks on it
}

// layerCount is how many characters a zonelayer published, or -1 when it published nothing.
func layerCount(view *stable.View, id sim.StateID) int {
	st, err := view.Read(id)
	if err != nil {
		return -1
	}
	return st.(zonelayerstate.ReadOnlyZoneLayerState).CharacterCount()
}
