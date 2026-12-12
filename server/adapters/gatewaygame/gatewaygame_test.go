package gatewaygame_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/deliverygametest"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/protobufencoder"
	"github.com/huykingsofm/project-b/server/adapters/deliverygamecluster"
	"github.com/huykingsofm/project-b/server/adapters/gatewaygame"
	gametest "github.com/huykingsofm/project-b/server/adapters/gatewaygame/gatewaygametest"
	"github.com/huykingsofm/project-b/server/adapters/gatewaygamecluster"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
)

// aRealWorld is the whole of the server but its main: the engines of the test world, the hub and
// the game of the delivery with the encoder of the protocol, the gateway with the game of the
// gateway, and the accounts in memory. The test steps the engines, and clients dial the URL.
type aRealWorld struct {
	cluster  *testkit.Cluster
	hub      *delivery.Hub[state.Tags]
	accounts *auth.Service
	url      string
}

func startARealWorld(t *testing.T) aRealWorld {
	t.Helper()
	store := stable.NewStateStore()
	directory := deliverygame.NewCharacterDirectory()
	characterCommands := deliverygamecluster.NewCharacterCommandSender()
	released := deliverygame.NewReleasedCharacterSender(
		directory, characterCommands, deliverygametest.NewAccounts(),
	)
	game := deliverygame.NewGame(testkit.World, directory, protobufencoder.Encoder{}, released)
	hub, err := delivery.NewHub(delivery.HubConfig[state.Tags]{
		Tags: game, ClaimObserver: game, Subscriptions: game, Routes: game, EventEncoder: game,
		Views: game, LatestCopySource: store, StateEvery: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	released.SetClaimHolders(hub)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		hub.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	o := testkit.Options(t, 7)
	o.Emitter, o.StableStore = hub, store
	cluster := testkit.NewCluster(t, o, 0)
	characterCommands.SetCluster(cluster.Cluster)
	commands := gatewaygamecluster.NewCommandSender(testkit.World)
	commands.SetCluster(cluster.Cluster)
	accounts := auth.New(authmemory.New(), auth.Options{AllowTemporary: true})
	world := gatewaygame.New(
		directory, commands, accounts, gatewaygame.Config{LookCount: 2, StartZones: []int{1}},
	)
	served := gatewaytest.Serve(t, gateway.Config{MaxCommandsPerTick: 100}, hub, accounts, world)
	return aRealWorld{cluster: cluster, hub: hub, accounts: accounts, url: served.URL}
}

// settle runs the engines for a few ticks and lets the hub take what they emitted. The commands
// that the clients sent come over a network, so it waits a moment for the gateway to take them
// first: the engines are stepped by the test, and a command that comes after the steps is not run.
func (aRealWorld aRealWorld) settle(t *testing.T) {
	t.Helper()
	time.Sleep(30 * time.Millisecond)
	testkit.Steps(t, aRealWorld.cluster, 8)
	aRealWorld.hub.WaitUntilCaughtUp()
}

// login dials, logs in as a guest, and returns the client.
func (aRealWorld aRealWorld) login(t *testing.T, name string) *gatewaytest.Client {
	t.Helper()
	c := gatewaytest.Dial(t, aRealWorld.url)
	c.SendTemporaryHello(name)
	return c
}

func TestAPlayerEntersTheWorldWalksAndWhoeverSeesItIsTold(t *testing.T) {
	w := startARealWorld(t)
	an, binh := w.login(t, "An"), w.login(t, "Binh")
	joined := gametest.Enter(t, an, "An", func() { w.settle(t) }) // the character 1
	gametest.Enter(t, binh, "Binh", func() { w.settle(t) })

	if joined.GetCharacterId() != 1 || joined.GetName() != "An" {
		t.Fatalf("the player was told %v, want the character 1 named An", joined)
	}
	view := gametest.ReceiveZoneLayerView(t, an)
	if view.GetViewerCharacterId() != 1 || view.GetViewerEntityId() == 0 {
		t.Fatalf("the state of the zonelayer is %v, want the character 1 as the viewer", view)
	}
	gametest.ReceiveZoneLayerView(t, binh)

	an.Send(gametest.MoveTo(2, &gamev1.Vec{X: 400, Y: 160}))
	w.settle(t)

	isResolved := func(m *gamev1.ServerMessage) bool { return m.GetCommandResolved() != nil }
	resolved := gametest.ReceiveMessage(t, an, "CommandResolved", isResolved).GetCommandResolved()
	if resolved.GetSeq() != 2 {
		t.Fatalf("the player was told %v, want its command 2 resolved", resolved)
	}

	for name, c := range map[string]*gatewaytest.Client{"the one that moved": an, "another": binh} {
		moved := gametest.ReceiveMessage(t, c, "EntityMoved", func(m *gamev1.ServerMessage) bool {
			return m.GetEntityMoved().GetEntityId() == view.GetViewerEntityId()
		}).GetEntityMoved()
		if moved.GetPath()[len(moved.GetPath())-1].GetX() <= moved.GetFrom().GetX() {
			t.Fatalf("%s was told %v: the character walks east", name, moved)
		}
	}
}

func TestAPlayerThatHasACharacterCannotCreateAnotherAndJoinsWithIt(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")

	c.Send(gametest.JoinWorld(1))
	got := gametest.ReceiveRefusal(t, c, 1)
	if got != gamev1.RefusalReason_REFUSAL_REASON_NO_CHARACTER {
		t.Fatalf("a JoinWorld with no character is refused for %v", got)
	}
	gametest.Enter(t, c, "An", func() { w.settle(t) })
	c.Send(gametest.CreateCharacter(2, "An again"))
	got = gametest.ReceiveRefusal(t, c, 2)
	if got != gamev1.RefusalReason_REFUSAL_REASON_HAS_CHARACTER {
		t.Fatalf("a second CreateCharacter is refused for %v", got)
	}
	c.Send(gametest.JoinWorld(3)) // a second JoinWorld: the character stands in the zonelayer
	w.settle(t)
	if view := gametest.ReceiveZoneLayerView(t, c); view.GetViewerCharacterId() != 1 {
		t.Fatalf("the player plays %d, want the character 1", view.GetViewerCharacterId())
	}
	if got := w.cluster.ZoneLayer(testkit.Layer1).State().CharacterCount(); got != 1 {
		t.Fatalf("the zonelayer holds %d characters, want 1", got)
	}
}

func TestACommandThatTheGameDoesNotTakeIsRefusedWithItsReason(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")

	c.Send(gametest.MoveTo(1, &gamev1.Vec{X: 400, Y: 160}))
	got := gametest.ReceiveRefusal(t, c, 1)
	if got != gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD {
		t.Fatalf("a move before entering is refused for %v", got)
	}
	c.Send(gametest.CreateCharacter(2, "  "))
	got = gametest.ReceiveRefusal(t, c, 2)
	if got != gamev1.RefusalReason_REFUSAL_REASON_BAD_NAME {
		t.Fatalf("an empty name is refused for %v", got)
	}
	for _, lookID := range []uint32{0, 3} {
		create := &gamev1.CreateCharacter{Name: "An", LookId: lookID, StartZone: 1}
		c.Send(gametest.Command(3, &gamev1.ClientMessage{
			Body: &gamev1.ClientMessage_CreateCharacter{CreateCharacter: create},
		}))
		got := gametest.ReceiveRefusal(t, c, 3)
		if got != gamev1.RefusalReason_REFUSAL_REASON_BAD_LOOK {
			t.Fatalf("the look %d, which is not one of the 2 looks, is refused for %v", lookID, got)
		}
	}
	for _, startZone := range []uint32{0, 2} {
		create := &gamev1.CreateCharacter{Name: "An", LookId: 1, StartZone: startZone}
		c.Send(gametest.Command(3, &gamev1.ClientMessage{
			Body: &gamev1.ClientMessage_CreateCharacter{CreateCharacter: create},
		}))
		got := gametest.ReceiveRefusal(t, c, 3)
		if got != gamev1.RefusalReason_REFUSAL_REASON_BAD_START_ZONE {
			t.Fatalf("the zone %d, which is not the zone 1 to start in, is refused for %v",
				startZone, got)
		}
	}
	gametest.Enter(t, c, "An", func() { w.settle(t) })
	gametest.ReceiveZoneLayerView(t, c)

	cases := []struct {
		frame  *transportv1.ClientFrame
		reason gamev1.RefusalReason
	}{
		{gametest.MoveTo(4), gamev1.RefusalReason_REFUSAL_REASON_BAD_MOVE},
		{
			gametest.MoveTo(5, makeTooManyPoints()...),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_MOVE,
		},
		{
			gametest.Chat(7, gamev1.ChatScope_CHAT_SCOPE_ZONE, ""),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_TEXT,
		},
		{
			gametest.Chat(8, gamev1.ChatScope_CHAT_SCOPE_ZONELAYER, strings.Repeat("x", 201)),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_TEXT,
		},
		{
			gametest.Chat(9, gamev1.ChatScope_CHAT_SCOPE_UNSPECIFIED, "hi"),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE,
		},
		{
			gametest.Command(10, &gamev1.ClientMessage{}),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE,
		},
		{
			gametest.Command(12, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_SetAuto{
				SetAuto: &gamev1.SetAuto{On: true, TargetKinds: 99},
			}}),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE,
		},
	}
	for _, test := range cases {
		c.Send(test.frame)
		seq := test.frame.GetGame().GetSeq()
		if got := gametest.ReceiveRefusal(t, c, seq); got != test.reason {
			t.Fatalf("the command %d is refused for %v, want %v", seq, got, test.reason)
		}
	}
	c.Send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_Game{
		Game: &transportv1.GameCommand{Seq: 11, Message: []byte{0xff, 0xff}},
	}})
	got = gametest.ReceiveRefusal(t, c, 11)
	if got != gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE {
		t.Fatalf("bytes that are not a message are refused for %v", got)
	}
}

func TestAPlayerThatChatsIsHeardByTheOtherInTheZonelayer(t *testing.T) {
	w := startARealWorld(t)
	an, binh := w.login(t, "An"), w.login(t, "Binh")
	gametest.Enter(t, an, "An", func() { w.settle(t) }) // An first, so that it is the character 1
	gametest.Enter(t, binh, "Binh", func() { w.settle(t) })
	gametest.ReceiveZoneLayerView(t, an)
	gametest.ReceiveZoneLayerView(t, binh)

	an.Send(gametest.Chat(2, gamev1.ChatScope_CHAT_SCOPE_ZONELAYER, "hello"))
	w.settle(t)

	heard := gametest.ReceiveMessage(t, binh, "ChatMessage", func(m *gamev1.ServerMessage) bool {
		return m.GetChatMessage() != nil
	}).GetChatMessage()
	if heard.GetText() != "hello" || heard.GetScope() != gamev1.ChatScope_CHAT_SCOPE_ZONELAYER {
		t.Fatalf("the other player heard %v", heard)
	}
}

func TestAnAccountWhoseCharacterTheWorldLostIsUnlinkedAndToldToMakeAnother(t *testing.T) {
	w := startARealWorld(t)
	token := gatewaytest.NewGuestToken(t)
	login, err := w.accounts.LoginGuest(token)
	if err != nil {
		t.Fatal(err)
	}
	// the states were deleted and the accounts kept: the account names a character that is gone
	if err := w.accounts.LinkCharacter(login.Player, 9); err != nil {
		t.Fatal(err)
	}
	c := gatewaytest.Dial(t, w.url)
	if welcome := c.SendGuestHello(token); !welcome.GetHasCharacter() {
		t.Fatal("the account is not told that it has a character")
	}

	c.Send(gametest.JoinWorld(1))

	got := gametest.ReceiveRefusal(t, c, 1)
	if got != gamev1.RefusalReason_REFUSAL_REASON_NO_CHARACTER {
		t.Fatalf("the JoinWorld is refused for %v, want NO_CHARACTER", got)
	}
	if _, linked, _ := w.accounts.CharacterOf(login.Player); linked {
		t.Fatal("the account is still linked to the character that the world lost")
	}
	created := gametest.Enter(t, c, "An", func() { w.settle(t) })
	if created.GetCharacterId() != 1 {
		t.Fatalf("the player made the character %d, want 1", created.GetCharacterId())
	}
}

func TestAPlayerWhoseConnectionClosesIsTakenOutOfTheWorld(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")
	gametest.Enter(t, c, "An", func() { w.settle(t) })
	gametest.ReceiveZoneLayerView(t, c)
	layer := w.cluster.ZoneLayer(testkit.Layer1)
	if layer.State().CharacterCount() != 1 {
		t.Fatalf("the zonelayer holds %d characters, want 1", layer.State().CharacterCount())
	}

	c.Close()

	for range 100 {
		w.settle(t)
		if layer.State().CharacterCount() == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the character of a player whose connection closed is still in the world")
}

// makeTooManyPoints is one more point than a move may go through (512).
func makeTooManyPoints() []*gamev1.Vec {
	points := make([]*gamev1.Vec, 513)
	for i := range points {
		points[i] = &gamev1.Vec{X: int32(i), Y: 1}
	}
	return points
}

func TestAPlayerPicksUpMovesSplitsAndDeletesItemsAndIsToldEachSlot(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")
	gametest.Enter(t, c, "An", func() { w.settle(t) })
	view := gametest.ReceiveZoneLayerView(t, c)
	if got := len(view.GetOwnInventory()); got != testkit.InventorySlotCount {
		t.Fatalf("the view has %d slots of the inventory, want %d", got, testkit.InventorySlotCount)
	}
	layer := w.cluster.ZoneLayer(testkit.Layer1).State()
	body, _ := layer.CharacterEntityByCharacterID(1)
	item := layer.AddItemEntity(action.RabbitFurItemID, 5, body.Position(), body.Position(), 0)

	slotOf := func(name string, slotIndex uint32) *gamev1.InventorySlot {
		t.Helper()
		return gametest.ReceiveMessage(t, c, name, func(m *gamev1.ServerMessage) bool {
			changed := m.GetInventorySlotChanged()
			return changed != nil && changed.GetSlotIndex() == slotIndex
		}).GetInventorySlotChanged().GetSlot()
	}
	c.Send(gametest.Command(2, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_PickUp{
		PickUp: &gamev1.PickUp{ItemEntityId: uint64(item)},
	}}))
	w.settle(t)
	furs := slotOf("the slot of the pick-up", 0)
	if furs.GetItemId() != uint32(action.RabbitFurItemID) || furs.GetCount() != 5 {
		t.Fatalf("the first slot holds %v, want the 5 furs", furs)
	}

	c.Send(gametest.Command(3, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_MoveItem{
		MoveItem: &gamev1.MoveItem{InventoryItemId: furs.GetInventoryItemId(), ToSlotIndex: 4},
	}}))
	w.settle(t)
	if moved := slotOf("the slot of the move", 4); moved.GetInventoryItemId() !=
		furs.GetInventoryItemId() || moved.GetCount() != 5 {
		t.Fatalf("the slot 4 holds %v, want the stack that moved", moved)
	}

	c.Send(gametest.Command(4, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_SplitItem{
		SplitItem: &gamev1.SplitItem{
			InventoryItemId: furs.GetInventoryItemId(), Count: 2, ToSlotIndex: 7,
		},
	}}))
	w.settle(t)
	if split := slotOf("the slot of the split", 7); split.GetCount() != 2 ||
		split.GetInventoryItemId() == furs.GetInventoryItemId() {
		t.Fatalf("the slot 7 holds %v, want 2 furs in a new stack", split)
	}

	c.Send(gametest.Command(5, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_DeleteItem{
		DeleteItem: &gamev1.DeleteItem{InventoryItemId: furs.GetInventoryItemId()},
	}}))
	w.settle(t)
	if deleted := slotOf("the slot of the delete", 4); deleted.GetCount() != 0 {
		t.Fatalf("the slot 4 holds %v after its stack was deleted, want nothing", deleted)
	}
}

func TestAPlayerWearsAndTakesOffASwordAndIsToldTheSlotAndTheModifier(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")
	gametest.Enter(t, c, "An", func() { w.settle(t) })
	if view := gametest.ReceiveZoneLayerView(t, c); len(view.GetOwnEquipment()) != 8 {
		t.Fatalf("the view has %d slots of equipment, want 8", len(view.GetOwnEquipment()))
	}
	layer := w.cluster.ZoneLayer(testkit.Layer1).State()
	body, _ := layer.CharacterEntityByCharacterID(1)
	item := layer.AddItemEntity(action.SwordItemID, 1, body.Position(), body.Position(), 0)
	c.Send(gametest.Command(2, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_PickUp{
		PickUp: &gamev1.PickUp{ItemEntityId: uint64(item)},
	}}))
	w.settle(t)
	sword := gametest.ReceiveMessage(t, c, "the slot of the sword",
		func(m *gamev1.ServerMessage) bool {
			return m.GetInventorySlotChanged().GetSlot().GetCount() == 1
		},
	).GetInventorySlotChanged().GetSlot()

	c.Send(gametest.Command(3, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_EquipItem{
		EquipItem: &gamev1.EquipItem{InventoryItemId: sword.GetInventoryItemId()},
	}}))
	w.settle(t)
	// the slot and the modifier are told at the same tick, in one frame
	told := gametest.ReceiveMessages(t, c, "the weapon and its modifier", 2,
		func(m *gamev1.ServerMessage) bool {
			return m.GetEquipmentSlotChanged() != nil || m.GetModifierAdded() != nil
		},
	)
	worn, added := told[0].GetEquipmentSlotChanged(), told[1].GetModifierAdded().GetModifier()
	if worn.GetSlotIndex() != 0 ||
		worn.GetSlot().GetInventoryItemId() != sword.GetInventoryItemId() {
		t.Fatalf("the slot told is %v, want the sword as the weapon", worn)
	}
	if added.GetAmount() != 1000 || added.GetStat() != uint32(state.StatPhysicalAttack) {
		t.Fatalf("the modifier told is %v, want 1000 more physical attack", added)
	}

	c.Send(gametest.Command(4, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_UnequipItem{
		UnequipItem: &gamev1.UnequipItem{SlotIndex: 0},
	}}))
	w.settle(t)
	removed := gametest.ReceiveMessage(t, c, "the end of the modifier",
		func(m *gamev1.ServerMessage) bool { return m.GetModifierRemoved() != nil },
	).GetModifierRemoved()
	if removed.GetModifierId() != added.GetModifierId() {
		t.Fatalf("the modifier removed is %v, want %d", removed, added.GetModifierId())
	}
}

func TestAPlayerLearnsAPassiveSkillAndUsesAPillAndIsToldTheSlotsAndTheCooldown(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")
	gametest.Enter(t, c, "An", func() { w.settle(t) })
	if view := gametest.ReceiveZoneLayerView(t, c); len(view.GetOwnSkillSlots()) != 6 ||
		len(view.GetOwnUsableItemSlots()) != 6 {
		t.Fatalf("the view has %d slots of skills and %d of items used, want 6 and 6",
			len(view.GetOwnSkillSlots()), len(view.GetOwnUsableItemSlots()))
	}
	layer := w.cluster.ZoneLayer(testkit.Layer1).State()
	body, _ := layer.CharacterEntityByCharacterID(1)
	focusItem := layer.AddItemEntity(
		action.MagicFocusItemID, 1, body.Position(), body.Position(), 0,
	)
	pillItem := layer.AddItemEntity(
		action.HealingPillItemID, 2, body.Position(), body.Position(), 0,
	)
	for seq, item := range []state.EntityID{focusItem, pillItem} {
		c.Send(gametest.Command(uint32(seq+2), &gamev1.ClientMessage{
			Body: &gamev1.ClientMessage_PickUp{PickUp: &gamev1.PickUp{ItemEntityId: uint64(item)}},
		}))
		w.settle(t)
	}
	holder, _ := w.cluster.ZoneLayer(testkit.Layer1).State().CharacterByID(1)
	slots := holder.Inventory().Slots()
	focus, pills := slots[0].InventoryItemID(), slots[1].InventoryItemID()

	c.Send(gametest.Command(4, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_LearnSkill{
		LearnSkill: &gamev1.LearnSkill{InventoryItemId: uint64(focus)},
	}}))
	w.settle(t)
	learned := gametest.ReceiveMessage(t, c, "the slot of the skill",
		func(m *gamev1.ServerMessage) bool { return m.GetSkillSlotChanged() != nil },
	).GetSkillSlotChanged()
	if learned.GetSlotIndex() != 0 || learned.GetSlot().GetInventoryItemId() != uint64(focus) ||
		learned.GetSlot().GetSkill().GetSkillId() != uint32(action.MagicFocusSkillID) {
		t.Fatalf("the slot told is %v, want the passive skill in the first", learned)
	}

	c.Send(gametest.Command(5, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_UseItem{
		UseItem: &gamev1.UseItem{InventoryItemId: uint64(pills)},
	}}))
	w.settle(t)
	cooldown := gametest.ReceiveMessage(t, c, "the cooldown of the pill",
		func(m *gamev1.ServerMessage) bool { return m.GetItemCooldownStarted() != nil },
	).GetItemCooldownStarted().GetCooldown()
	if cooldown.GetItemId() != uint32(action.HealingPillItemID) ||
		cooldown.GetMillisecondsLeft() != 5_000 {
		t.Fatalf("the cooldown told is %v, want 5 s of the pill", cooldown)
	}
}
