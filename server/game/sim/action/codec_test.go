package action_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/errs"
)

// everyAction has one action of every ID of the register, with every field set to something that is
// not the zero value, private fields included: an action that waits in a scheduler is partly run.
func everyAction() map[sim.ActionID]sim.BaseAction {
	stats := state.CharacterStats{MaxHealth: 100, WalkSpeedPerSecond: 250, Radius: 256}
	character, err := zonelayerstate.NewCharacter(7, "Binh", stats)
	if err != nil {
		panic(err)
	}
	character.SetHealth(80)
	character.SetSkills(state.Skills{state.Skill{ID: action.NormalAttackSkillID}})
	at := state.Vec{X: -300, Y: 9000}
	area := tilemap.AreaOf(tilemap.Cell{X: 12, Y: 0}, tilemap.Cell{X: 15, Y: 11})
	tiles, err := tilemap.New(16, 12, state.Vec{X: 96, Y: 96}, tilemaptest.Block(8, 0, 4, 4))
	if err != nil {
		panic(err)
	}
	normalAttack := action.ZoneLayerCharacterSkillCastAction{
		CharacterID: 3, SkillID: action.NormalAttackSkillID, TargetCharacterID: 4, Seq: 11,
	}
	return map[sim.ActionID]sim.BaseAction{
		action.WorldChatPrivateSendActionID: action.WorldChatPrivateSendAction{FromID: 1, ToID: 2,
			Text: "psst"},
		action.ZoneChatSendActionID: action.ZoneChatSendAction{FromID: 3,
			Text: "hello"},
		action.ZoneCharacterEnterActionID: action.ZoneCharacterEnterAction{Character: character},
		action.ZoneLayerChatSendActionID: action.ZoneLayerChatSendAction{FromID: 3,
			Text: "hello"},
		action.ZoneLayerCharacterEnterActionID: action.ZoneLayerCharacterEnterAction{
			Character: character, At: at},
		action.ZoneLayerCharacterMoveToActionID: action.ZoneLayerCharacterMoveToAction{
			CharacterID: 3, Walk: tilemap.NewWalk([]state.Vec{{X: 900, Y: 450}}), ActivityNumber: 4,
			Seq: 12,
		},
		action.ZoneLayerCharacterMoveToReplaceActionID: action.
			ZoneLayerCharacterMoveToReplaceAction{CharacterID: 3},
		action.ZoneLayerCharacterSkillCastActionID: normalAttack,
		action.ZoneLayerCharacterNormalAttackTriggerActionID: action.
			ZoneLayerCharacterNormalAttackTriggerAction{CharacterID: 3, TargetID: 4, Seq: 12},
		action.ZoneLayerCharacterDamageActionID: action.ZoneLayerCharacterDamageAction{
			CasterCharacterID: 1, TargetCharacterID: 2, SkillID: action.DragonFlightSkillID,
			Kind: action.MagicDamage, DamageScaleBasisPoints: 8_000,
		},
		action.ZoneLayerCharacterShieldGrantActionID: action.ZoneLayerCharacterShieldGrantAction{
			CharacterID: 3, Duration: 20,
		},
		action.ZoneLayerCharacterRegenActionID: action.ZoneLayerCharacterRegenAction{},
		action.ZoneLayerCharacterExitToActionID: action.ZoneLayerCharacterExitToAction{
			CharacterID: 3, ExitEntityID: anEntityID(9),
		},
		action.ZoneLayerCharacterItemPickupActionID: action.ZoneLayerCharacterItemPickupAction{
			CharacterID: 3, ItemEntityID: anEntityID(12),
		},
		action.ZoneLayerCharacterItemDeleteActionID: action.ZoneLayerCharacterItemDeleteAction{
			CharacterID: 3, InventoryItemID: 1 << 40,
		},
		action.ZoneLayerCharacterItemSplitActionID: action.ZoneLayerCharacterItemSplitAction{
			CharacterID: 3, InventoryItemID: 7, Count: 300, ToSlotIndex: 39,
		},
		action.ZoneLayerCharacterItemMoveActionID: action.ZoneLayerCharacterItemMoveAction{
			CharacterID: 3, InventoryItemID: 7, ToSlotIndex: 12,
		},
		action.ZoneLayerCharacterLootDropActionID: action.ZoneLayerCharacterLootDropAction{
			Species: state.SpeciesRabbit, At: at,
		},
		action.ZoneLayerCharacterItemEquipActionID: action.ZoneLayerCharacterItemEquipAction{
			CharacterID: 3, InventoryItemID: 1 << 40,
		},
		action.ZoneLayerCharacterItemUnequipActionID: action.ZoneLayerCharacterItemUnequipAction{
			CharacterID: 3, SlotIndex: 7,
		},
		action.ZoneLayerCharacterModifierExpireActionID: action.
			ZoneLayerCharacterModifierExpireAction{CharacterID: 3, ModifierID: 1 << 33},
		action.ZoneLayerCharacterSkillLearnActionID: action.ZoneLayerCharacterSkillLearnAction{
			CharacterID: 3, InventoryItemID: 1 << 40,
		},
		action.ZoneLayerCharacterSkillUnlearnActionID: action.ZoneLayerCharacterSkillUnlearnAction{
			CharacterID: 3, InventoryItemID: 1 << 40,
		},
		action.ZoneLayerCharacterRunSetActionID: action.ZoneLayerCharacterRunSetAction{
			CharacterID: 3, Run: true, Seq: 9,
		},
		action.ZoneLayerCharacterKillRewardGrantActionID: action.
			ZoneLayerCharacterKillRewardGrantAction{
			KillerCharacterID: 3, SpiritualQi: 500, Experience: 20,
		},
		action.ZoneLayerCharacterSeclusionSetActionID: action.ZoneLayerCharacterSeclusionSetAction{
			CharacterID: 3, On: true,
		},
		action.ZoneLayerCharacterPotentialSpendActionID: action.
			ZoneLayerCharacterPotentialSpendAction{
			CharacterID: 3, GroupName: "strength", Points: 4,
		},
		action.ZoneLayerCharacterPotentialResetActionID: action.
			ZoneLayerCharacterPotentialResetAction{CharacterID: 3},
		action.ZoneLayerCharacterRespawnActionID: action.
			ZoneLayerCharacterRespawnAction{CharacterID: 3},
		action.ZoneLayerCharacterDeadBodyHideActionID: action.
			ZoneLayerCharacterDeadBodyHideAction{CharacterID: 3},
		action.ZoneLayerCharacterSayActionID: action.
			ZoneLayerCharacterSayAction{CharacterID: 3, Kind: state.BubbleKill, Variant: 300},
		action.ZoneLayerCharacterBreakthroughActionID: action.
			ZoneLayerCharacterBreakthroughAction{
			CharacterID: 3, Pills: []state.InventoryItemID{5, 5, 9},
		},
		action.ZoneSpiritualQiShareActionID: action.ZoneSpiritualQiShareAction{Every: 20},
		action.ZoneSpiritualQiDemandRecordActionID: action.ZoneSpiritualQiDemandRecordAction{
			ZoneLayerID: 9, Units: 4_000,
		},
		action.ZoneLayerSpiritualQiDemandSendActionID: action.ZoneLayerSpiritualQiDemandSendAction{
			Every: 20,
		},
		action.ZoneLayerSpiritualQiGrantShareActionID: action.ZoneLayerSpiritualQiGrantShareAction{
			Amount: 1_000,
		},
		action.ZoneLayerCharacterSkillSlotMoveActionID: action.
			ZoneLayerCharacterSkillSlotMoveAction{
			CharacterID: 3, InventoryItemID: 9, ToSlotIndex: 5,
		},
		action.ZoneLayerCharacterUsableItemSlotSetActionID: action.
			ZoneLayerCharacterUsableItemSlotSetAction{CharacterID: 3, SlotIndex: 5, ItemID: 11},
		action.ZoneLayerCharacterItemUseActionID: action.ZoneLayerCharacterItemUseAction{
			CharacterID: 3, InventoryItemID: 1 << 40,
		},
		action.ZoneLayerCharacterDragonFlightTriggerActionID: action.
			ZoneLayerCharacterDragonFlightTriggerAction{
			CharacterID: 3, TargetPoint: state.Vec{X: -40, Y: 900}, Seq: 13,
		},
		action.WorldClockSyncActionID: action.WorldClockSyncAction{UnixMs: 1_800_000_000_000},
		action.ZoneClockSyncActionID:  action.ZoneClockSyncAction{UnixMs: 1_800_000_000_001},
		action.ZoneLayerClockSyncActionID: action.ZoneLayerClockSyncAction{
			UnixMs: 1_800_000_000_002,
		},
		action.WorldHiddenAddActionID:  action.WorldHiddenAddAction{},
		action.HiddenClockSyncActionID: action.HiddenClockSyncAction{UnixMs: 1_800_000_000_003},
		action.ZoneLayerCharacterHideActionID: action.ZoneLayerCharacterHideAction{
			CharacterID: 1 << 40,
		},
		action.HiddenCharacterAddActionID: action.HiddenCharacterAddAction{
			Hidden: hiddenstate.HiddenCharacter{
				Character: character,
				From: hiddenstate.From{
					ZoneLayerID: sim.NewStateID(state.ZoneLayerType, 3), Position: at,
				},
				HiddenAtUnixMilliseconds: 1_800_000_000_004,
			},
		},
		action.HiddenCharacterShowActionID: action.HiddenCharacterShowAction{CharacterID: 1 << 40},
		action.HiddenCharacterRemoveActionID: action.HiddenCharacterRemoveAction{
			CharacterID: 1 << 40,
		},
		action.WorldPlayerJoinActionID: action.WorldPlayerJoinAction{
			PlayerID: 1 << 40, CharacterID: 3,
		},
		action.ZoneLayerSkillEntityDragonFlightMoveActionID: action.
			ZoneLayerSkillEntityDragonFlightMoveAction{
			EntityID: 12, CasterCharacterID: 3, DamageScaleBasisPoints: 15_000,
			HitCharacterIDs: []state.CharacterID{4, 1 << 40},
		},
		action.ZoneLayerItemEntityAddActionID: action.ZoneLayerItemEntityAddAction{
			ItemID: 8, Count: 5, At: at, From: state.Vec{X: at.X - 24, Y: at.Y - 24}, Expiry: 40,
		},
		action.ZoneLayerItemEntityRemoveActionID: action.ZoneLayerItemEntityRemoveAction{
			EntityID: anEntityID(12),
		},
		action.WorldZoneAddActionID: action.WorldZoneAddAction{Tiles: tiles},
		action.WorldZoneSpawnerAddActionID: action.WorldZoneSpawnerAddAction{
			ZoneID: 3, Place: aSpawnerSpec().SpawnerPlace,
		},
		action.ZoneSpawnerAddActionID: action.ZoneSpawnerAddAction{
			Spec: aSpawnerSpec(), Template: aTemplate(),
			Group: state.Group{ID: 4, ShareSight: true},
		},
		action.ZoneZoneLayerCreateActionID: action.ZoneZoneLayerCreateAction{
			Capacity: 40, RegenEvery: 10,
		},
		action.ZoneLayerPopulateActionID:        action.ZoneLayerPopulateAction{},
		action.ZoneLayerSpawnersRequestActionID: action.ZoneLayerSpawnersRequestAction{},
		action.ZoneSpawnersSendActionID:         action.ZoneSpawnersSendAction{ZoneLayerID: 8},
		action.ZoneExitAddActionID: action.ZoneExitAddAction{
			Area: area, ToZoneID: 5, Arrival: state.Vec{X: 3, Y: -4},
		},
		action.WorldZoneExitAddActionID: action.WorldZoneExitAddAction{
			FromZoneID: 6, Area: area, ToZoneID: 5, Arrival: state.Vec{X: 3, Y: -4},
		},
		action.ZoneLayerCharactersRemoveActionID: action.ZoneLayerCharactersRemoveAction{
			CharacterIDs: []state.CharacterID{3, 1 << 40, 9},
		},
		action.WorldCharacterForgetActionID: action.WorldCharacterForgetAction{
			CharacterID: 3,
		},
		action.WorldPlayerCharacterCreateActionID: action.WorldPlayerCharacterCreateAction{
			PlayerID: 1 << 40, Name: "An", GroupID: 7, LookID: 1, StartZone: 3,
		},
		action.WorldCharacterCreateActionID: action.WorldCharacterCreateAction{
			Template: aTemplate(), Group: 6, SpawnerID: 2, ZoneLayerID: 9, At: at,
		},
		action.ZoneLayerCharacterAutoModeRunActionID: action.ZoneLayerCharacterAutoModeRunAction{
			CharacterID: 8, Round: 3,
		},
		action.ZoneLayerCharacterAutoModeSetActionID: action.ZoneLayerCharacterAutoModeSetAction{
			CharacterID: 8, On: true, TargetKinds: monstersAndOthers,
			PickupGroups:        state.PickupEquipment | state.PickupMaterial,
			SkipOwnedSkillBooks: true, ItemsFirst: true,
		},
		action.ZoneLayerSpawnerAddActionID: action.ZoneLayerSpawnerAddAction{
			Spawner: entity.NewSpawnerEntity(
				7, aSpawnerSpec(), aTemplate(), state.Group{ID: 4, ShareSight: true},
			),
		},
		action.ZoneLayerSpawnerSpawnActionID: action.ZoneLayerSpawnerSpawnAction{
			SpawnerID: 3, Fill: true,
		},
		action.ZoneLayerCorpseEntityRemoveActionID: action.ZoneLayerCorpseEntityRemoveAction{
			EntityID: 12,
		},
		action.ZoneLayerCharacterCorpseLayActionID: action.ZoneLayerCharacterCorpseLayAction{
			CharacterID: 8,
		},
	}
}

// anEntityID is the ID of the entity that a zonelayer gave the number local.
func anEntityID(local uint64) state.EntityID {
	return state.EntityID(local)
}

func codecs(t testing.TB) *sim.Codecs {
	t.Helper()
	codecs := sim.NewCodecs()
	if err := errs.Join(onfail.Register(codecs), action.Register(codecs)); err != nil {
		t.Fatal(err)
	}
	return codecs
}

func TestEveryActionOfTheRegisterHasACodecAndComesBackAsItWas(t *testing.T) {
	actions, codecs := everyAction(), codecs(t)
	last := action.ZoneLayerCorpseEntityRemoveActionID
	_, retired := registerSize(t, "id.go")
	for id := sim.ActionID(1); id <= last; id++ {
		if slices.Contains(retired, id) {
			continue
		}
		action, ok := actions[id]
		if !ok {
			t.Fatalf("the action with the ID %d has no sample in this test", id)
		}
		if action.ID() != id {
			t.Fatalf("the sample for %d is a %T, which has the ID %d", id, action, action.ID())
		}
		if !codecs.Actions.Has(id) {
			t.Fatalf("%T has no decoder", action)
		}
		var writer binary.Writer
		if err := sim.EncodeAction(&writer, action); err != nil {
			t.Fatalf("%T: %v", action, err)
		}
		reader := binary.NewReader(writer.B)
		got, err := codecs.DecodeAction(reader, 1)
		if err != nil || reader.Left() != 0 {
			t.Fatalf("%T: error %v, %d bytes left", action, err, reader.Left())
		}
		if !reflect.DeepEqual(got, action) {
			t.Fatalf("%T came back as %+v, want %+v", action, got, action)
		}
	}
}

func TestEveryActionOfThePackageIsRegisteredForItsOwnStateType(t *testing.T) {
	// an action of a zonelayer can be sent to a zonelayer and to no other state: the types the
	// compiler checked when it was registered
	codecs := codecs(t)
	for id, action := range everyAction() {
		var writer binary.Writer
		if err := sim.EncodeAction(&writer, action); err != nil {
			t.Fatal(err)
		}
		decoded, err := codecs.DecodeAction(binary.NewReader(writer.B), 1)
		if err != nil {
			t.Fatal(err)
		}
		_, world := decoded.(sim.Action[*worldstate.State])
		_, zone := decoded.(sim.Action[*zonestate.State])
		_, layer := decoded.(sim.Action[*zonelayerstate.State])
		_, hidden := decoded.(sim.Action[*hiddenstate.State])
		matched := 0
		for _, included := range []bool{world, zone, layer, hidden} {
			if included {
				matched++
			}
		}
		if matched != 1 {
			t.Errorf("the action %d (%T) is an action of %v, %v, %v and %v",
				id, action, world, zone, layer, hidden)
		}
	}
}

// The IDs that the messages of these tests go to.
var (
	worldID = sim.NewStateID(state.WorldType, 1)
	zoneID  = sim.NewStateID(state.ZoneType, 1)
	layerID = sim.NewStateID(state.ZoneLayerType, 1)
)

// aMessageOfEveryKind returns messages that between them use every kind of OnFail, a message
// inside a message, and each type of state.
func aMessageOfEveryKind() []sim.Message {
	actions := everyAction()
	layerActions := func() []sim.Action[*zonelayerstate.State] {
		return []sim.Action[*zonelayerstate.State]{
			actions[action.ZoneLayerCharacterMoveToActionID].(sim.Action[*zonelayerstate.State]),
			actions[action.ZoneLayerChatSendActionID].(sim.Action[*zonelayerstate.State]),
		}
	}
	layer := func(onFail sim.OnFail) sim.Message {
		return sim.NewActionMessage(layerID, onFail, layerActions()...).
			Stamp(sim.Header{From: 2, Seq: 77}).Again()
	}
	undo := sim.NewActionMessage(
		layerID, onfail.Drop{},
		actions[action.ZoneLayerItemEntityAddActionID].(sim.Action[*zonelayerstate.State]),
	)
	return []sim.Message{
		layer(onfail.Retry{}),
		layer(onfail.Drop{}),
		layer(onfail.Redirect{To: layerID + 1}),
		layer(onfail.Escalate{To: zoneID}),
		layer(onfail.Compensate{With: undo}),
		layer(onfail.Compensate{With: sim.NewActionMessage[*zonestate.State](
			zoneID, onfail.Compensate{With: undo},
		)}),
		sim.NewActionMessage(
			zoneID, onfail.Drop{},
			actions[action.ZoneChatSendActionID].(sim.Action[*zonestate.State]),
		),
		sim.NewActionMessage(
			worldID, onfail.Drop{},
			actions[action.WorldChatPrivateSendActionID].(sim.Action[*worldstate.State]),
		),
		sim.NewActionMessage[*worldstate.State](worldID, onfail.Drop{}),
	}
}

func TestAMessageOfEveryKindComesBackWholeAndCutBytesAreAnErrorNeverAPanic(t *testing.T) {
	codecs := codecs(t)
	registerStates(t, codecs)
	for index, message := range aMessageOfEveryKind() {
		var writer binary.Writer
		if err := sim.EncodeMessage(&writer, message); err != nil {
			t.Fatalf("message %d: %v", index, err)
		}
		reader := binary.NewReader(writer.B)
		got, err := codecs.DecodeMessage(reader, 1)
		if err != nil || reader.Left() != 0 {
			t.Fatalf("message %d: error %v, %d bytes left", index, err, reader.Left())
		}
		if !reflect.DeepEqual(got, message) {
			t.Fatalf("message %d came back as %+v, want %+v", index, got, message)
		}
		for prefixLength := range writer.B { // every proper prefix
			if _, err := codecs.DecodeMessage(binary.NewReader(writer.B[:prefixLength]),
				1); err == nil {
				t.Fatalf("message %d: %d of %d bytes were read", index, prefixLength, len(writer.B))
			}
		}
		for at := range writer.B { // every byte made something else
			bad := append([]byte(nil), writer.B...)
			bad[at] ^= 0xff
			codecs.DecodeMessage(binary.NewReader(bad), 1) // an error or a message, no panic
		}
	}
}

// decodeZoneWithNoMap reads nothing: these tests write messages, and no state.
func decodeZoneWithNoMap(*binary.Reader, codec.Version) (*zonestate.State, error) {
	return nil, nil
}

// registerStates registers the states, which a message needs to be read back: it says the type of
// state its actions are for.
func registerStates(t testing.TB, codecs *sim.Codecs) {
	t.Helper()
	for _, register := range []error{
		codecs.RegisterState(worldstate.DecodeState),
		codecs.RegisterState(decodeZoneWithNoMap),
		codecs.RegisterState(action.DecodeZoneLayerState),
	} {
		if register != nil {
			t.Fatal(register)
		}
	}
}

// A plan finds the actions of an actor by a column keyed by the actor, so what Actor returns can be
// compared with ==.
func TestTheActorOfEveryActionThatHasOneCanBeCompared(t *testing.T) {
	matched := 0
	for id, action := range everyAction() {
		actor := action.Actor()
		if actor == nil {
			continue
		}
		matched++
		if !reflect.TypeOf(actor).Comparable() {
			t.Errorf("the actor of the action %d (%T) is a %T: it cannot be compared", id, action,
				actor)
		}
	}
	if matched == 0 {
		t.Fatal("no action of the game has an actor: the test checks nothing")
	}
}

// aTemplate is a template of a monster with every field set to something that is not the zero
// value.
func aTemplate() state.CharacterTemplate {
	return state.CharacterTemplate{
		Species: state.SpeciesRabbit,
		Stats: state.CharacterStats{
			MaxHealth: 10, PhysicalAttack: 6, PhysicalDefense: 2, MagicAttack: 3, MagicDefense: 4,
			CriticalRateBasisPoints: 500, CriticalDamageBasisPoints: 15_000, Accuracy: 7, Dodge: 8,
			WalkSpeedPerSecond: 120, SightUnits: 9, Radius: 16, Enlightenment: 10, Luck: 11,
			Visibility: state.VisibleToAll,
		},
		Skills: state.Skills{
			state.Skill{ID: action.NormalAttackSkillID},
		},
		CorpseTicks: 100, InventorySlotCount: 40,
		Auto: state.AutoMode{
			Enabled: true, Home: state.Vec{X: 5, Y: 6}, PatrolRange: 192, PatrolMovePercent: 50,
			PatrolMaxDistance: 120, ActivityRange: 512,
			EngageRange: 256, ChaseRange: 384,
			TargetKinds:   state.TargetOtherGroupPlayers,
			ReactionTicks: 20, Focus: 3,
			PickupGroups:        state.PickupSkillBooks | state.PickupMaterial,
			SkipOwnedSkillBooks: true, ItemsFirst: true,
		},
	}
}

// aSpawnerSpec is a spawner with every field set to something that is not the zero value.
func aSpawnerSpec() state.SpawnerSpec {
	return state.SpawnerSpec{
		Species: state.SpeciesRabbit, Center: state.Vec{X: 1568, Y: 3808}, Radius: 350,
		MaxAlive: 15, RefillEveryTicks: 100,
	}
}
