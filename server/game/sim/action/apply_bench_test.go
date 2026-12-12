package action_test

import (
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// the IDs of the states that these benchmarks put in a world of their own
var (
	benchZoneID      = sim.NewStateID(state.ZoneType, 1)
	benchOtherZoneID = sim.NewStateID(state.ZoneType, 2)
	benchLayerID     = sim.NewStateID(state.ZoneLayerType, 1)
	benchOtherLayer  = sim.NewStateID(state.ZoneLayerType, 2)
	benchWorldID     = sim.NewStateID(state.WorldType, 1)
	benchHiddenID    = sim.NewStateID(state.HiddenType, 1)
)

// benchLootConfiguration is what a rabbit drops in these benchmarks: two kinds, each always.
var benchLootConfiguration = map[string]string{
	"monster.rabbit.loot":                                  `["rabbit_fur", "healing_pill"]`,
	"monster.rabbit.loot.rabbit_fur.chance_basis_points":   "10000",
	"monster.rabbit.loot.rabbit_fur.count":                 "2",
	"monster.rabbit.loot.healing_pill.chance_basis_points": "10000",
	"monster.rabbit.loot.healing_pill.count":               "1",
}

// benchStable is a reader of the states that the actions of these benchmarks read.
type benchStable map[sim.StateID]sim.State

func (benchStable benchStable) Read(id sim.StateID) (sim.State, error) {
	if known, found := benchStable[id]; found {
		return known, nil
	}
	return nil, sim.ErrStateNotFound
}

// benchApply measures one Apply of the action on a copy of the state, as an engine of the state
// would run it: the registry is new for each run and is emptied after it. The copy is part of what
// is measured, so the table of the results gives the cost of the copy beside it.
func benchApply[S sim.State](
	b *testing.B, name string, base S, stable benchStable, action sim.Action[S], tick uint64,
) {
	b.Run(name, func(b *testing.B) {
		plan := sim.NewPlan[S]()
		ctx := &sim.Context{Self: benchLayerID, Tick: tick, Rand: rand.New(rand.NewPCG(1, 2))}
		configuration := testkit.ConfigSnapshotWith(b, benchLootConfiguration)
		b.ReportAllocs()
		for b.Loop() {
			cloned := base.Clone().(S)
			reg := &sim.ActionRegistry[S]{
				Me: ctx.Self, Tick: tick, Stable: stable, StartConfig: configuration,
			}
			action.Apply(ctx, cloned, reg, plan)
			reg.Take()
			reg.TakeSelf()
			reg.TakeDirectiveRequests()
			plan.Reset()
		}
	})
}

// benchClone measures the copy that benchApply makes, with nothing applied.
func benchClone[S sim.State](b *testing.B, name string, base S) {
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = base.Clone().(S)
		}
	})
}

// benchTiles is the map of the zones of these benchmarks: 10 by 5 tiles with the spawn at (1, 2).
func benchTiles(b *testing.B) *tilemap.TileMap {
	return tilemaptest.New(b, 40, 20, state.Vec{X: 96, Y: 160}, nil)
}

// benchLayer is a zonelayer of the zone 1 with the characters 1 and 2 on the map, the first with
// half of its inventory full, and an item on the ground near it.
func benchLayer(b *testing.B) (*zonelayerstate.State, state.EntityID) {
	cloned := zonelayerstate.NewState(benchZoneID, benchWorldID)
	cloned.AddCharacterEntity(newCharacter(1, "a", 100, 1000, 256), state.Vec{X: 1500, Y: 2500})
	cloned.AddCharacterEntity(newCharacter(2, "b", 100, 1000, 256), state.Vec{X: 2000, Y: 2500})
	cloned.AddItemToCharacter(1, action.SwordItemID, testInventorySlotCount/2-1, 1)
	cloned.AddItemToCharacter(1, action.RabbitFurItemID, 10, 99)
	item := cloned.AddItemEntity(
		action.RabbitFurItemID, 3, state.Vec{X: 1600, Y: 2500}, state.Vec{X: 1600, Y: 2500}, 0,
	)
	return cloned, item
}

func BenchmarkApplyZoneLayerActions(b *testing.B) {
	layer, item := benchLayer(b)
	zone := zonestate.NewState(benchWorldID, benchTiles(b))
	exitArea := state.Rect{Min: state.Vec{X: 1000, Y: 2000}, Max: state.Vec{X: 2000, Y: 3000}}
	zone.AddExit(exitArea, benchOtherZoneID, state.Vec{X: 5500, Y: 2500})
	other := zonestate.NewState(benchWorldID, benchTiles(b))
	other.AddZoneLayer(benchOtherLayer, 10)
	stable := benchStable{
		benchZoneID: zone, benchOtherZoneID: other, benchWorldID: benchWorldWithHidden(),
	}
	exitEntity := state.EntityID(1)

	benchClone(b, "the copy of the state", layer)
	benchApply(b, "Damage", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterDamageAction{
				CasterCharacterID: 1, TargetCharacterID: 2, Kind: action.PhysicalDamage,
				DamageScaleBasisPoints: 10_000,
			},
		), 10)
	benchApply(b, "Enter", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterEnterAction{
			Character: newCharacter(3, "c", 100, 1000, 256), At: state.Vec{X: 3500, Y: 2500},
		}), 10)
	benchApply(b, "ExitTo", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterExitToAction{CharacterID: 1, ExitEntityID: exitEntity},
		), 10)
	benchApply(b, "CharacterHide", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterHideAction{CharacterID: 1}),
		10)
	benchApply(b, "CharactersRemove", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharactersRemoveAction{CharacterIDs: []state.CharacterID{1, 2}},
		), 10)
	benchApply(b, "ItemPickup", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterItemPickupAction{CharacterID: 1, ItemEntityID: item},
		), 10)
	benchApply(b, "Move", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterMoveToAction{
				CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 2000, Y: 2000}}),
			},
		), 10)
	benchApply(b, "MoveReplace", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: 1},
		), 10)
	benchApply(b, "SkillCast", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterSkillCastAction{
				CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
			},
		), 10)
	benchApply(b, "NormalAttackTrigger", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterNormalAttackTriggerAction{CharacterID: 1, TargetID: 2},
		), 10)
	benchApply(b, "Regen", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterRegenAction{Every: 10}), 10)
	benchApply(b, "ShieldGrant", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterShieldGrantAction{CharacterID: 1, Duration: 5},
		), 10)
	benchApply(b, "SpawnersRequest", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerSpawnersRequestAction{}), 10)
	benchApply(b, "ChatSend", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerChatSendAction{FromID: 1, Text: "hello"}),
		10)
	furs := benchInventoryItemID(b, layer, action.RabbitFurItemID)
	benchApply(b, "ItemDelete", layer, stable,
		sim.Action[*zonelayerstate.State](
			action.ZoneLayerCharacterItemDeleteAction{CharacterID: 1, InventoryItemID: furs},
		), 10)
	benchApply(b, "ItemSplit", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterItemSplitAction{
			CharacterID: 1, InventoryItemID: furs, Count: 4,
			ToSlotIndex: testInventorySlotCount - 1,
		}), 10)
	benchApply(b, "ItemMove", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterItemMoveAction{
			CharacterID: 1, InventoryItemID: furs, ToSlotIndex: 0,
		}), 10)
	benchApply(b, "LootDrop", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterLootDropAction{
			Species: state.SpeciesRabbit, At: state.Vec{X: 2500, Y: 2500},
		}), 10)
	sword := benchInventoryItemID(b, layer, action.SwordItemID)
	benchApply(b, "ItemEquip", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterItemEquipAction{
			CharacterID: 1, InventoryItemID: sword,
		}), 10)
	// a copy whose character 1 wears a sword, and has a modifier that ends at the tick 1
	worn := layer.Clone().(*zonelayerstate.State)
	worn.EquipCharacterItem(1, sword, 0, []state.Modifier{{
		Stat: state.StatPhysicalAttack, Amount: 10, Kind: state.FlatModifierKind,
	}})
	ending, _ := worn.AddCharacterModifier(1, state.Modifier{
		Stat: state.StatDodge, Amount: 5, Kind: state.FlatModifierKind, ExpiresAtTick: 1,
	})
	worn.AdvanceTick()
	benchApply(b, "ItemUnequip", worn, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterItemUnequipAction{
			CharacterID: 1, SlotIndex: 0,
		}), 1)
	benchApply(b, "ModifierExpire", worn, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterModifierExpireAction{
			CharacterID: 1, ModifierID: ending,
		}), 1)
	// a copy whose character 1 holds the item of the passive skill and pills, and has lost health
	holding := layer.Clone().(*zonelayerstate.State)
	holding.AddItemToCharacter(1, action.MagicFocusItemID, 1, 1)
	holding.AddItemToCharacter(1, action.HealingPillItemID, 5, 20)
	body, _ := holding.CharacterEntityByCharacterID(1)
	holding.DamageEntity(body.ID(), 50, 0)
	focus := benchInventoryItemID(b, holding, action.MagicFocusItemID)
	benchApply(b, "SkillLearn", holding, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterSkillLearnAction{
			CharacterID: 1, InventoryItemID: focus,
		}), 10)
	pills := benchInventoryItemID(b, holding, action.HealingPillItemID)
	benchApply(b, "ItemUse", holding, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterItemUseAction{
			CharacterID: 1, InventoryItemID: pills,
		}), 10)
	benchApply(b, "UsableItemSlotSet", holding, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterUsableItemSlotSetAction{
			CharacterID: 1, SlotIndex: 0, ItemID: action.HealingPillItemID,
		}), 10)
	learned := holding.Clone().(*zonelayerstate.State)
	focusSkill := state.Skill{ID: action.MagicFocusSkillID}
	learned.LearnCharacterSkill(1, focus, focusSkill, []state.Modifier{{
		Stat: state.StatMagicAttack, Amount: 10, Kind: state.FlatModifierKind,
	}})
	benchApply(b, "SkillUnlearn", learned, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterSkillUnlearnAction{
			CharacterID: 1, InventoryItemID: focus,
		}), 10)
	benchApply(b, "SkillSlotMove", learned, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterSkillSlotMoveAction{
			CharacterID: 1, InventoryItemID: focus, ToSlotIndex: 5,
		}), 10)
	// a copy whose character 1 has learned dragon flight, one where it charges it, and one with
	// its dragons sent from it through the character 2
	casting := layer.Clone().(*zonelayerstate.State)
	casting.AddItemToCharacter(1, action.DragonFlightItemID, 1, 1)
	dragonFlight, _ := action.NewSkill("dragon_flight")
	casting.LearnCharacterSkill(
		1, benchInventoryItemID(b, casting, action.DragonFlightItemID), dragonFlight, nil,
	)
	toward := state.Vec{X: 2500, Y: 2500}
	benchApply(b, "DragonFlightTrigger press", casting, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterDragonFlightTriggerAction{
			CharacterID: 1, TargetPoint: toward,
		}), 10)
	charging := casting.Clone().(*zonelayerstate.State)
	charging.StartCharacterActivity(1, action.DragonFlightChargeActivity{
		Toward: toward, StartTick: 0, HoldEndTick: 60,
	}, toward)
	benchApply(b, "DragonFlightTrigger release", charging, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerCharacterDragonFlightTriggerAction{
			CharacterID: 1, TargetPoint: toward,
		}), 10)
	flying := casting.Clone().(*zonelayerstate.State)
	dragons := action.DragonFlightEntityDetail{
		Origin: state.Vec{X: 1500, Y: 2500}, Toward: toward, StartUnits: 42, RangeUnits: 443,
		RadiusUnits: 42, SpeedPerSecond: 406, UnitsPerTick: 20,
	}
	dragonsID := flying.AddSkillEntity(
		action.DragonFlightSkillID, 1, dragons.Position(), dragons.RadiusUnits, dragons,
	)
	benchApply(b, "SkillEntityDragonFlightMove", flying, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerSkillEntityDragonFlightMoveAction{
			EntityID: dragonsID, CasterCharacterID: 1, DamageScaleBasisPoints: 15_000,
		}), 10)
	benchApply(b, "ItemEntityAdd", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerItemEntityAddAction{
			ItemID: 7, Count: 2, At: state.Vec{X: 2500, Y: 2500}, Expiry: 100,
		}), 10)
	benchApply(b, "ItemEntityRemove", layer, stable,
		sim.Action[*zonelayerstate.State](action.ZoneLayerItemEntityRemoveAction{EntityID: item}),
		10)
}

// benchInventoryItemID is the stack of the kind that the character 1 holds.
func benchInventoryItemID(
	b *testing.B, layer *zonelayerstate.State, itemID state.ItemID,
) state.InventoryItemID {
	character, _ := layer.CharacterByID(1)
	for _, slot := range character.Inventory().Slots() {
		if slot.ItemID() == itemID {
			return slot.InventoryItemID()
		}
	}
	b.Fatalf("the character holds no item %d", itemID)
	return 0
}

func BenchmarkApplyZoneActions(b *testing.B) {
	zone := zonestate.NewState(benchWorldID, benchTiles(b))
	zone.AddZoneLayer(benchLayerID, 10)
	stable := benchStable{benchLayerID: zonelayerstate.NewState(benchZoneID, benchWorldID)}
	exitArea := state.Rect{Min: state.Vec{X: 1000, Y: 2000}, Max: state.Vec{X: 2000, Y: 3000}}

	benchClone(b, "the copy of the state", zone)
	benchApply(b, "CharacterEnter", zone, stable,
		sim.Action[*zonestate.State](action.ZoneCharacterEnterAction{
			Character: newCharacter(3, "c", 100, 1000, 256),
		}), 10)
	benchApply(b, "ChatSend", zone, stable,
		sim.Action[*zonestate.State](action.ZoneChatSendAction{FromID: 1, Text: "hello"}), 10)
	benchApply(b, "ExitAdd", zone, stable,
		sim.Action[*zonestate.State](action.ZoneExitAddAction{
			Area: exitArea, ToZoneID: benchOtherZoneID, Arrival: state.Vec{X: 5500, Y: 2500},
		}), 10)
	benchApply(b, "ZoneLayerCreate", zone, stable,
		sim.Action[*zonestate.State](
			action.ZoneZoneLayerCreateAction{Capacity: 10, RegenEvery: 10},
		), 10)
}

func BenchmarkApplyWorldActions(b *testing.B) {
	world := benchWorldWithHidden()
	world.AddZone(benchZoneID)
	world.AddZone(benchOtherZoneID)
	exitArea := state.Rect{Min: state.Vec{X: 1000, Y: 2000}, Max: state.Vec{X: 2000, Y: 3000}}

	benchClone(b, "the copy of the state", world)
	benchApply(b, "CharacterForget", world, nil,
		sim.Action[*worldstate.State](action.WorldCharacterForgetAction{CharacterID: 1}), 10)
	benchApply(b, "ChatPrivateSend", world, nil,
		sim.Action[*worldstate.State](
			action.WorldChatPrivateSendAction{FromID: 10, ToID: 20, Text: "psst"},
		), 10)
	benchApply(b, "PlayerCharacterCreate", world, nil,
		sim.Action[*worldstate.State](
			action.WorldPlayerCharacterCreateAction{
				PlayerID: 5, Name: "An", LookID: 1, StartZone: 1,
			},
		), 10)
	benchApply(b, "PlayerJoin", world, nil,
		sim.Action[*worldstate.State](action.WorldPlayerJoinAction{PlayerID: 5, CharacterID: 1}),
		10)
	benchApply(b, "HiddenAdd", world, nil,
		sim.Action[*worldstate.State](action.WorldHiddenAddAction{}), 10)
	benchApply(b, "ZoneAdd", world, nil,
		sim.Action[*worldstate.State](action.WorldZoneAddAction{Tiles: benchTiles(b)}), 10)
	benchApply(b, "ZoneExitAdd", world, nil,
		sim.Action[*worldstate.State](action.WorldZoneExitAddAction{
			FromZoneID: benchZoneID, Area: exitArea, ToZoneID: benchOtherZoneID,
			Arrival: state.Vec{X: 5500, Y: 2500},
		}), 10)
}

func BenchmarkApplyHiddenActions(b *testing.B) {
	layer, _ := benchLayer(b)
	zone := zonestate.NewState(benchWorldID, benchTiles(b))
	zone.AddZoneLayer(benchLayerID, 10)
	world := benchWorldWithHidden()
	world.AddZone(benchZoneID)
	stable := benchStable{benchWorldID: world, benchZoneID: zone, benchLayerID: layer}
	hidden := hiddenstate.NewState(benchWorldID).WithTickMs(1000)
	hidden.SyncClock(1_800_000_000_000)
	character, _ := layer.Clone().(*zonelayerstate.State).RemoveCharacterEntityToMove(1)
	character.Leave(10, 100)
	hidden.HideCharacter(hiddenstate.HiddenCharacter{
		Character: character,
		From: hiddenstate.From{
			ZoneLayerID: benchLayerID, Position: state.Vec{X: 1500, Y: 2500},
		},
		HiddenAtUnixMilliseconds: 1_799_999_990_000,
	})
	hidden.TakeEvents()

	benchClone(b, "the copy of the state", hidden)
	benchApply(b, "CharacterAdd", hidden, stable,
		sim.Action[*hiddenstate.State](action.HiddenCharacterAddAction{
			Hidden: hiddenstate.HiddenCharacter{Character: newCharacter(3, "c", 100, 1000, 256)},
		}), 10)
	benchApply(b, "CharacterShow", hidden, stable,
		sim.Action[*hiddenstate.State](action.HiddenCharacterShowAction{CharacterID: 1}), 10)
	benchApply(b, "CharacterRemove", hidden, stable,
		sim.Action[*hiddenstate.State](action.HiddenCharacterRemoveAction{CharacterID: 1}), 10)
	benchApply(b, "ClockSync", hidden, stable,
		sim.Action[*hiddenstate.State](action.HiddenClockSyncAction{UnixMs: 1_800_000_001_000}),
		10)
}

// benchWorldWithHidden is a world whose hidden engine is benchHiddenID.
func benchWorldWithHidden() *worldstate.State {
	world := worldstate.NewState()
	world.HandleDirective(nil, nil, sim.DirectiveResponse{
		Kind: sim.DirectiveCreateEngine, Tag: []byte{worldstate.TagHidden}, Engine: benchHiddenID,
	})
	return world
}
