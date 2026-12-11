package protobufencoder_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/sim"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/protobufencoder"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zoneevent "github.com/huykingsofm/project-b/server/game/sim/state/zone/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/text"
)

var (
	at     = state.Vec{X: 1000, Y: -2000}
	to     = state.Vec{X: 3000, Y: 1000}
	vec    = func(v state.Vec) *gamev1.Vec { return &gamev1.Vec{X: v.X, Y: v.Y} }
	zoneID = sim.NewStateID(state.ZoneType, 2)
)

func messageOf(t *testing.T, entry []byte, number uint32) *gamev1.ServerMessage {
	t.Helper()
	var batch transportv1.EventBatch
	if err := proto.Unmarshal(entry, &batch); err != nil {
		t.Fatalf("the entry is not a field of an EventBatch: %v", err)
	}
	if len(batch.Events) != 1 || batch.Events[0].Number != number {
		t.Fatalf("the entry holds %v, want one event with the number %d", batch.Events, number)
	}
	var message gamev1.ServerMessage
	if err := proto.Unmarshal(batch.Events[0].Message, &message); err != nil {
		t.Fatalf("the event is not a ServerMessage: %v", err)
	}
	return &message
}

// linhStats are the stats of the character that the tests tell of, and linhProtocolStats the same
// as the protocol says them.
var (
	linhStats = state.CharacterStats{
		MaxHealth: 100, PhysicalAttack: 17, PhysicalDefense: 4, SightUnits: 640, Radius: 400,
	}
	linhProtocolStats = &gamev1.CharacterStats{
		MaxHealth: 100, PhysicalAttack: 17, PhysicalDefense: 4, SightUnits: 640, Radius: 400,
	}
)

func TestEveryEventThatAClientIsToldIsItsMessage(t *testing.T) {
	character := &gamev1.CharacterDetail{
		CharacterId: 5, Name: "Linh", Health: 90, GroupId: 3, SharesSight: true,
		Stats: linhProtocolStats, Gait: gamev1.Gait_GAIT_WALK,
	}
	cases := []struct {
		event sim.Event
		want  *gamev1.ServerMessage
	}{
		{
			zonelayerevent.CharacterEntered{
				EntityID: 8, CharacterID: 5, ZoneID: zoneID, Name: "Linh", Pos: at, Radius: 400,
				Health: 90, Stats: linhStats,
				Group: state.Group{ID: 3, ShareSight: true},
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityAppeared{
				EntityAppeared: &gamev1.EntityAppeared{Entity: &gamev1.Entity{
					EntityId: 8, Kind: gamev1.EntityKind_ENTITY_KIND_CHARACTER, Pos: vec(at),
					Radius: 400, Detail: &gamev1.Entity_Character{Character: character},
				}},
			}},
		},
		{
			zonelayerevent.StaticEntityAppeared{EntityID: 11, Spec: state.StaticSpec{
				TypeID: 4, Origin: at, Width: 3, Height: 2, Scale: 1100,
				Collision: []state.CellOffset{{DX: 0, DY: 0}, {DX: 2, DY: 1}},
			}},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityAppeared{
				EntityAppeared: &gamev1.EntityAppeared{Entity: &gamev1.Entity{
					EntityId: 11, Kind: gamev1.EntityKind_ENTITY_KIND_STATIC, Pos: vec(at),
					Detail: &gamev1.Entity_Static{Static: &gamev1.StaticDetail{
						TypeId: 4, WidthCells: 3, HeightCells: 2, ScalePermille: 1100,
						Collision: []uint32{0, 0, 2, 1},
					}},
				}},
			}},
		},
		{
			zonelayerevent.StaticEntityChanged{EntityID: 11, Spec: state.StaticSpec{
				TypeID: 4, Origin: at, Width: 3, Height: 2, Scale: 1100,
				Collision: []state.CellOffset{{DX: 1, DY: 1}},
			}},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_StaticChanged{
				StaticChanged: &gamev1.StaticChanged{EntityId: 11, Static: &gamev1.StaticDetail{
					TypeId: 4, WidthCells: 3, HeightCells: 2, ScalePermille: 1100,
					Collision: []uint32{1, 1},
				}},
			}},
		},
		{
			zonelayerevent.StaticEntityRemoved{
				EntityID: 11, Box: state.Rect{Min: at, Max: to},
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDisappeared{
				EntityDisappeared: &gamev1.EntityDisappeared{EntityId: 11, At: vec(at)},
			}},
		},
		{
			zonelayerevent.ItemAppeared{EntityID: 9, ItemID: 3, Count: 2, Pos: at, From: at},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityAppeared{
				EntityAppeared: &gamev1.EntityAppeared{Entity: &gamev1.Entity{
					EntityId: 9, Kind: gamev1.EntityKind_ENTITY_KIND_ITEM, Pos: vec(at),
					Detail: &gamev1.Entity_Item{Item: &gamev1.ItemDetail{ItemId: 3, Count: 2}},
				}},
			}},
		},
		{
			zonelayerevent.ItemAppeared{
				EntityID: 9, ItemID: 3, Count: 2, Pos: at, From: state.Vec{X: 1, Y: 2},
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityAppeared{
				EntityAppeared: &gamev1.EntityAppeared{Entity: &gamev1.Entity{
					EntityId: 9, Kind: gamev1.EntityKind_ENTITY_KIND_ITEM, Pos: vec(at),
					Detail: &gamev1.Entity_Item{Item: &gamev1.ItemDetail{ItemId: 3, Count: 2}},
				}, From: &gamev1.Vec{X: 1, Y: 2}},
			}},
		},
		{
			zonelayerevent.SkillEntityAppeared{Entity: state.EntityView{
				ID: 12, Kind: state.SkillEntityKindID, Pos: at, Radius: 42,
				SkillID: action.DragonFlightSkillID, CasterEntityID: 8,
				SkillEntityMilliseconds: 150,
				SkillEntityDetail: action.DragonFlightEntityDetail{
					Origin: to, Toward: at, StartUnits: 42, RangeUnits: 443, RadiusUnits: 42,
					SpeedPerSecond: 406, TravelledUnits: 20,
				},
			}},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityAppeared{
				EntityAppeared: &gamev1.EntityAppeared{Entity: &gamev1.Entity{
					EntityId: 12, Kind: gamev1.EntityKind_ENTITY_KIND_SKILL_ENTITY, Pos: vec(at),
					Radius: 42, Detail: &gamev1.Entity_SkillEntity{
						SkillEntity: &gamev1.SkillEntityDetail{
							SkillId: uint32(action.DragonFlightSkillID), CasterEntityId: 8,
							MillisecondsSinceStart: 150,
							Detail: &gamev1.SkillEntityDetail_DragonFlight{
								DragonFlight: &gamev1.DragonFlightEntity{
									Origin: vec(to), Toward: vec(at), StartUnits: 42,
									RangeUnits: 443, DistanceUnits: 62, SpeedPerSecond: 406,
									RadiusUnits: 42,
								},
							},
						},
					},
				}},
			}},
		},
		{
			zonelayerevent.SkillEntityDisappeared{EntityID: 12, At: at},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDisappeared{
				EntityDisappeared: &gamev1.EntityDisappeared{EntityId: 12, At: vec(at)},
			}},
		},
		{
			zonelayerevent.CharacterLeft{EntityID: 8, CharacterID: 5, At: at},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDisappeared{
				EntityDisappeared: &gamev1.EntityDisappeared{EntityId: 8, At: vec(at)},
			}},
		},
		{
			zonelayerevent.ItemDisappeared{EntityID: 9, At: at},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDisappeared{
				EntityDisappeared: &gamev1.EntityDisappeared{EntityId: 9, At: vec(at)},
			}},
		},
		{
			zonelayerevent.ItemDisappeared{EntityID: 9, At: at, PickedBy: 4},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDisappeared{
				EntityDisappeared: &gamev1.EntityDisappeared{
					EntityId: 9, At: vec(at), IntoEntityId: 4,
				},
			}},
		},
		{
			zonelayerevent.CharacterInventoryFull{CharacterID: 5},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_InventoryFull{
				InventoryFull: &gamev1.InventoryFull{},
			}},
		},
		{
			zonelayerevent.EntityMoved{EntityID: 8, From: at, Path: []state.Vec{to}},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityMoved{
				EntityMoved: &gamev1.EntityMoved{
					EntityId: 8, From: vec(at), Path: []*gamev1.Vec{vec(to)},
				},
			}},
		},
		{
			zonelayerevent.EntityMoved{EntityID: 8, From: at, Path: []state.Vec{to, at}, Facing: 3},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityMoved{
				EntityMoved: &gamev1.EntityMoved{
					EntityId: 8, From: vec(at), Path: []*gamev1.Vec{vec(to), vec(at)}, Facing: 3,
				},
			}},
		},
		{
			zonelayerevent.EntityHealthChanged{EntityID: 8, Change: -10, Health: 80, SkillID: 3},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_HealthChanged{
				HealthChanged: &gamev1.HealthChanged{
					EntityId: 8, Change: -10, Health: 80, SkillId: 3,
				},
			}},
		},
		{
			zonelayerevent.EntityDied{EntityID: 8, At: at},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDied{
				EntityDied: &gamev1.EntityDied{EntityId: 8, At: vec(at)},
			}},
		},
		{
			zonelayerevent.ChatMessageSent{FromID: 5, Text: "hi", SentAtUnixMs: 1_800_000_000_012},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_ChatMessage{
				ChatMessage: &gamev1.ChatMessage{
					Scope: gamev1.ChatScope_CHAT_SCOPE_ZONELAYER, FromCharacterId: 5, Text: "hi",
					SentAtUnixMs: 1_800_000_000_012,
				},
			}},
		},
		{
			zoneevent.ChatMessageSent{FromID: 5, Text: "hi", SentAtUnixMs: 1_800_000_000_012},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_ChatMessage{
				ChatMessage: &gamev1.ChatMessage{
					Scope: gamev1.ChatScope_CHAT_SCOPE_ZONE, FromCharacterId: 5, Text: "hi",
					SentAtUnixMs: 1_800_000_000_012,
				},
			}},
		},
		{
			zoneevent.ExitAdded{
				EntityID: 4, Area: state.Rect{Min: at, Max: to}, ToZoneID: zoneID, Arrival: to,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_ExitAdded{
				ExitAdded: &gamev1.ExitAdded{Exit: &gamev1.Exit{
					EntityId: 4, Area: &gamev1.Rect{Min: vec(at), Max: vec(to)},
					ToZoneId: uint64(zoneID), Arrival: vec(to),
				}},
			}},
		},
		{
			zonelayerevent.CharacterInventorySlotChanged{
				CharacterID: 5, SlotIndex: 4, InventoryItemID: 9, ItemID: 3, Count: 2,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_InventorySlotChanged{
				InventorySlotChanged: &gamev1.InventorySlotChanged{
					SlotIndex: 4,
					Slot:      &gamev1.InventorySlot{InventoryItemId: 9, ItemId: 3, Count: 2},
				},
			}},
		},
		{
			zonelayerevent.CharacterEquipmentSlotChanged{
				CharacterID: 5, SlotIndex: 2, InventoryItemID: 9, ItemID: 4,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EquipmentSlotChanged{
				EquipmentSlotChanged: &gamev1.EquipmentSlotChanged{
					SlotIndex: 2,
					Slot:      &gamev1.InventorySlot{InventoryItemId: 9, ItemId: 4, Count: 1},
				},
			}},
		},
		{
			zonelayerevent.CharacterEquipmentSlotChanged{CharacterID: 5, SlotIndex: 2},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_EquipmentSlotChanged{
				EquipmentSlotChanged: &gamev1.EquipmentSlotChanged{
					SlotIndex: 2, Slot: &gamev1.InventorySlot{},
				},
			}},
		},
		{
			zonelayerevent.CharacterSkillSlotChanged{
				CharacterID: 5, SlotIndex: 1, InventoryItemID: 9,
				Skill: state.Skill{ID: action.NormalAttackSkillID},
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_SkillSlotChanged{
				SkillSlotChanged: &gamev1.SkillSlotChanged{SlotIndex: 1, Slot: &gamev1.SkillSlot{
					InventoryItemId: 9, Skill: &gamev1.SkillDetail{SkillId: 1},
				}},
			}},
		},
		{
			zonelayerevent.CharacterSkillSlotChanged{CharacterID: 5, SlotIndex: 1},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_SkillSlotChanged{
				SkillSlotChanged: &gamev1.SkillSlotChanged{SlotIndex: 1, Slot: &gamev1.SkillSlot{}},
			}},
		},
		{
			zonelayerevent.CharacterUsableItemSlotChanged{CharacterID: 5, SlotIndex: 3, ItemID: 11},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_UsableItemSlotChanged{
				UsableItemSlotChanged: &gamev1.UsableItemSlotChanged{SlotIndex: 3, ItemId: 11},
			}},
		},
		{
			zonelayerevent.CharacterItemCooldownStarted{
				CharacterID: 5, ItemID: 11, Milliseconds: 5_000,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_ItemCooldownStarted{
				ItemCooldownStarted: &gamev1.ItemCooldownStarted{
					Cooldown: &gamev1.ItemCooldown{ItemId: 11, MillisecondsLeft: 5_000},
				},
			}},
		},
		{
			zonelayerevent.CharacterEffectShown{
				CharacterID: 5, EntityID: 8, Kind: state.EffectBreakthroughSuccess,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_CharacterEffect{
				CharacterEffect: &gamev1.CharacterEffect{
					EntityId: 8,
					Kind:     gamev1.CharacterEffectKind_CHARACTER_EFFECT_KIND_BREAKTHROUGH_SUCCESS,
				},
			}},
		},
		{
			zonelayerevent.CharacterSaid{
				CharacterID: 5, EntityID: 8, Kind: state.BubbleBreakthroughFailure, Variant: 4,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_Said{Said: &gamev1.Said{
				EntityId: 8, Kind: gamev1.BubbleKind_BUBBLE_KIND_BREAKTHROUGH_FAILURE, Variant: 4,
			}}},
		},
		{
			zonelayerevent.CharacterSkillCooldownStarted{
				CharacterID: 5, SkillID: 3, Milliseconds: 3_000,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_SkillCooldownStarted{
				SkillCooldownStarted: &gamev1.SkillCooldownStarted{
					Cooldown: &gamev1.SkillCooldown{SkillId: 3, MillisecondsLeft: 3_000},
				},
			}},
		},
		{
			zonelayerevent.CharacterModifierAdded{CharacterID: 5, Modifier: state.Modifier{
				ID: 3, Source: 9, Stat: state.StatWalkSpeedPerSecond, Amount: -500,
				Kind: state.BasisPointsModifierKind, ExpiresAtTick: 70,
			}, MillisecondsLeft: 3_500},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_ModifierAdded{
				ModifierAdded: &gamev1.ModifierAdded{CharacterId: 5, Modifier: &gamev1.Modifier{
					ModifierId: 3, SourceInventoryItemId: 9,
					Stat:   uint32(state.StatWalkSpeedPerSecond),
					Amount: -500, Kind: gamev1.ModifierKind_MODIFIER_KIND_BASIS_POINTS,
					MillisecondsLeft: 3_500,
				}},
			}},
		},
		{
			zonelayerevent.CharacterModifierRemoved{
				CharacterID: 5, ModifierID: 3, Reason: zonelayerevent.ModifierExpired,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_ModifierRemoved{
				ModifierRemoved: &gamev1.ModifierRemoved{
					CharacterId: 5, ModifierId: 3,
					Reason: gamev1.ModifierRemovalReason_MODIFIER_REMOVAL_REASON_EXPIRED,
				},
			}},
		},
		{
			zonelayerevent.CharacterPublicChanged{
				EntityID: 8, Energy: 4, WeaponItemID: 4,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_PublicChanged{
				PublicChanged: &gamev1.PublicChanged{
					EntityId: 8, Stats: &gamev1.CharacterStats{}, Energy: 4,
					WeaponItemId: 4,
				},
			}},
		},
		{
			worldevent.PlayerCharacterCreated{PlayerID: 7, CharacterID: 3, Name: "An"},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_PlayerCharacterCreated{
				PlayerCharacterCreated: &gamev1.PlayerCharacterCreated{CharacterId: 3, Name: "An"},
			}},
		},
		{
			worldevent.PrivateChatMessageSent{
				FromID: 7, ToID: 8, Text: "psst", SentAtUnixMs: 1_800_000_000_012,
			},
			&gamev1.ServerMessage{Body: &gamev1.ServerMessage_PrivateChatMessage{
				PrivateChatMessage: &gamev1.PrivateChatMessage{
					FromPlayerId: 7, ToPlayerId: 8, Text: "psst", SentAtUnixMs: 1_800_000_000_012,
				},
			}},
		},
	}
	engine := sim.NewStateID(state.ZoneLayerType, 1)
	for _, c := range cases {
		entry := protobufencoder.Encoder{}.EncodeEvent(engine, 4, c.event)
		if got := messageOf(t, entry, 4); !proto.Equal(got, c.want) {
			t.Errorf("%T is %v, want %v", c.event, got, c.want)
		}
	}
}

func TestTheEntriesOfSeveralEventsPutOneAfterTheOtherAreOneEventBatch(t *testing.T) {
	encoder := protobufencoder.Encoder{}
	engine := sim.NewStateID(state.ZoneLayerType, 1)
	first := encoder.EncodeEvent(engine, 0, zonelayerevent.EntityDied{EntityID: 1, At: at})
	second := encoder.EncodeEvent(engine, 1, zonelayerevent.EntityDied{EntityID: 2, At: to})
	joined := append(first, second...)

	var batch transportv1.EventBatch
	if err := proto.Unmarshal(joined, &batch); err != nil {
		t.Fatal(err)
	}
	if len(batch.Events) != 2 || batch.Events[0].Number != 0 || batch.Events[1].Number != 1 {
		t.Fatalf("the events are %v, want the numbers 0 and 1 in order", batch.Events)
	}
}

func TestAnEventThatAClientIsNeverToldGivesNoBytes(t *testing.T) {
	events := []sim.Event{
		struct{ Hidden int }{},
		worldevent.PlayerLeft{PlayerID: 7, CharacterID: 3}, // only the adapter is told
	}
	for _, e := range events {
		if entry := (protobufencoder.Encoder{}).EncodeEvent(0, 0, e); len(entry) != 0 {
			t.Fatalf("the entry of %T is %d bytes, want none", e, len(entry))
		}
	}
}

func TestTextThatIsNotUTF8IsWrittenWithTheReplacementCharacter(t *testing.T) {
	entry := protobufencoder.Encoder{}.EncodeEvent(
		0, 0, zonelayerevent.ChatMessageSent{FromID: 5, Text: "a\xffb"},
	)
	if got := messageOf(t, entry, 0).GetChatMessage().GetText(); got != "a�b" {
		t.Fatalf("the text is %q, want a\\uFFFDb", got)
	}
}

func TestTheViewsOfTheThreeEnginesAreTheirEngineView(t *testing.T) {
	encoder := protobufencoder.Encoder{
		ItemKinds: []state.ItemKind{
			{ItemID: 1, Group: state.EquipmentItemGroup, EquipmentSlot: 2},
			{ItemID: 9, Group: state.ActiveSkillItemGroup, SkillID: 3},
		},
		ContentThings: []text.ContentThing{
			{Kind: "item", Number: 1, Name: "sword", Properties: []text.Property{
				{Name: "physical_attack", Value: text.Quantity(-5, "flat"), Shown: true},
				{Name: "slot", Value: text.Thing("equipment_slot", "weapon")},
				{Name: "maker", Value: text.Raw("Ann")},
				{Name: "note", Value: text.Nested(text.Text{Key: "note.old", Params: []text.Param{
					{Name: "age", Value: text.Quantity(3, "count")},
				}})},
			}},
			{Kind: "species", Number: 1, Name: "rabbit"},
		},
	}

	layer, err := encoder.EncodeZoneLayerView(0, zonelayer.ZoneLayerView{
		ZoneID: zoneID, ViewerCharacterID: 5, ViewerEntityID: 8,
		OwnStats: state.CharacterStats{MaxHealth: 100, Luck: 4},
		OwnProgress: state.CharacterProgress{
			SpiritualQi: 7, MajorRealm: 2, MinorRealm: 1, Experience: 9, Level: 5,
			PotentialPoints: 3, PotentialSpentPoints: 2,
			PotentialAdded: state.CharacterStats{MaxHealth: 20},
		},
		GroupMembers: []zonelayer.GroupMemberView{{
			CharacterID: 6, Stats: state.CharacterStats{SightUnits: 90},
			Progress: state.CharacterProgress{Level: 1},
		}},
		OwnSkillSlots: []zonelayer.SkillSlotView{
			{InventoryItemID: 4, Skill: state.Skill{ID: action.MagicFocusSkillID}}, {},
		},
		OwnUsableItemSlots: []state.ItemID{0, 11},
		OwnItemCooldowns:   []zonelayer.ItemCooldownView{{ItemID: 11, MillisecondsLeft: 950}},
		OwnSkillCooldowns:  []zonelayer.SkillCooldownView{{SkillID: 3, MillisecondsLeft: 2_000}},
		Entities: []state.EntityView{
			{
				ID: 8, Kind: state.CharacterKindID, Pos: at, Radius: 400, CharacterID: 5,
				Name: "Linh", Health: 90, Group: 3, SharesSight: true,
				Stats: linhStats, LookID: 4, MajorRealm: 2, WeaponItemID: 7,
			},
			{ID: 9, Kind: state.ItemKindID, Pos: to, ItemID: 3, Count: 2},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	wantLayer := &gamev1.EngineView{Body: &gamev1.EngineView_Zonelayer{
		Zonelayer: &gamev1.ZoneLayerView{
			ZoneId: uint64(zoneID), ViewerCharacterId: 5, ViewerEntityId: 8,
			OwnStats: &gamev1.CharacterStats{MaxHealth: 100, Luck: 4},
			OwnProgress: &gamev1.CharacterProgress{
				SpiritualQi: 7, MajorRealm: 2, MinorRealm: 1, Experience: 9, Level: 5,
				PotentialPoints: 3, PotentialSpentPoints: 2,
				PotentialAdded: &gamev1.CharacterStats{MaxHealth: 20},
			},
			GroupMembers: []*gamev1.GroupMember{{
				CharacterId: 6, Stats: &gamev1.CharacterStats{SightUnits: 90},
				Progress: &gamev1.CharacterProgress{
					Level: 1, PotentialAdded: &gamev1.CharacterStats{},
				},
			}},
			OwnSkillSlots: []*gamev1.SkillSlot{
				{InventoryItemId: 4, Skill: &gamev1.SkillDetail{SkillId: 2}}, {},
			},
			OwnUsableItemSlots: []uint32{0, 11},
			OwnItemCooldowns:   []*gamev1.ItemCooldown{{ItemId: 11, MillisecondsLeft: 950}},
			OwnSkillCooldowns:  []*gamev1.SkillCooldown{{SkillId: 3, MillisecondsLeft: 2_000}},
			Entities: []*gamev1.Entity{
				{
					EntityId: 8, Kind: gamev1.EntityKind_ENTITY_KIND_CHARACTER, Pos: vec(at),
					Radius: 400, Detail: &gamev1.Entity_Character{
						Character: &gamev1.CharacterDetail{
							CharacterId: 5, Name: "Linh", Health: 90, GroupId: 3, SharesSight: true,
							Stats: linhProtocolStats, LookId: 4, MajorRealm: 2, WeaponItemId: 7,
							Gait: gamev1.Gait_GAIT_WALK,
						},
					},
				},
				{
					EntityId: 9, Kind: gamev1.EntityKind_ENTITY_KIND_ITEM, Pos: vec(to),
					Detail: &gamev1.Entity_Item{Item: &gamev1.ItemDetail{ItemId: 3, Count: 2}},
				},
			},
		},
	}}

	zoneBytes, err := encoder.EncodeZoneView(0, zone.ZoneView{
		WidthCells: 32, HeightCells: 16, Walls: []byte{1, 2, 3, 4},
		Terrain: []zone.TerrainView{{Kind: state.TerrainRoad, Bits: []byte{5, 6, 7, 8}}},
		Exits: []zone.ExitView{{
			ID: 4, Area: state.Rect{Min: at, Max: to}, ToZoneID: zoneID, Arrival: to,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	wantZone := &gamev1.EngineView{Body: &gamev1.EngineView_Zone{Zone: &gamev1.ZoneView{
		WidthCells: 32, HeightCells: 16, Walls: []byte{1, 2, 3, 4},
		Terrain: []*gamev1.Terrain{{Kind: uint32(state.TerrainRoad), Cells: []byte{5, 6, 7, 8}}},
		Exits: []*gamev1.Exit{{
			EntityId: 4, Area: &gamev1.Rect{Min: vec(at), Max: vec(to)}, ToZoneId: uint64(zoneID),
			Arrival: vec(to),
		}},
	}}}

	worldBytes, err := encoder.EncodeWorldView(0, world.WorldView{OwnCharacterID: 7})
	if err != nil {
		t.Fatal(err)
	}
	wantWorld := &gamev1.EngineView{Body: &gamev1.EngineView_World{World: &gamev1.WorldView{
		OwnCharacterId: 7,
		ItemKinds: []*gamev1.ItemKind{
			{ItemId: 1, Group: gamev1.ItemGroup_ITEM_GROUP_EQUIPMENT, EquipmentSlotIndex: 2},
			{ItemId: 9, Group: gamev1.ItemGroup_ITEM_GROUP_ACTIVE_SKILL, SkillId: 3},
		},
		Content: &gamev1.ContentView{Things: []*gamev1.ContentThing{
			{Kind: "item", Number: 1, Name: "sword", Properties: []*gamev1.ContentProperty{
				{Name: "physical_attack", Shown: true, Value: &gamev1.TextValue{
					Value: &gamev1.TextValue_Quantity{Quantity: &gamev1.Quantity{
						Amount: -5, Unit: "flat",
					}},
				}},
				{Name: "slot", Value: &gamev1.TextValue{Value: &gamev1.TextValue_Thing{
					Thing: &gamev1.TextThing{Kind: "equipment_slot", Name: "weapon"},
				}}},
				{Name: "maker", Value: &gamev1.TextValue{Value: &gamev1.TextValue_Raw{Raw: "Ann"}}},
				{Name: "note", Value: &gamev1.TextValue{Value: &gamev1.TextValue_Text{
					Text: &gamev1.Text{Key: "note.old", Params: []*gamev1.TextParam{
						{Name: "age", Value: &gamev1.TextValue{Value: &gamev1.TextValue_Quantity{
							Quantity: &gamev1.Quantity{Amount: 3, Unit: "count"},
						}}},
					}},
				}}},
			}},
			{Kind: "species", Number: 1, Name: "rabbit"},
		}},
	}}}

	for _, c := range []struct {
		name  string
		bytes []byte
		want  *gamev1.EngineView
	}{
		{"zonelayer", layer, wantLayer},
		{"zone", zoneBytes, wantZone},
		{"world", worldBytes, wantWorld},
	} {
		var got gamev1.EngineView
		if err := proto.Unmarshal(c.bytes, &got); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !proto.Equal(&got, c.want) {
			t.Errorf("%s: the view is %v, want %v", c.name, &got, c.want)
		}
	}
}

func TestTheEventsOfSightAreTheMessagesOfAppearingDisappearingAndSight(t *testing.T) {
	var e protobufencoder.Encoder
	entered := zonelayerevent.EntityEnteredSight{
		Entity: state.EntityView{
			ID: 8, Kind: state.CharacterKindID, Pos: at, Radius: 24, Facing: 3, CharacterID: 5,
			Name: "Linh", Health: 9, Stats: state.CharacterStats{MaxHealth: 10,
				WalkSpeedPerSecond: 3},
		},
		Owners: []state.SightOwner{state.SightOwnerOfCharacter(5)},
	}
	appeared := messageOf(t, e.EncodeEvent(0, 1, entered), 1).GetEntityAppeared().GetEntity()
	if appeared.GetEntityId() != 8 || appeared.Kind != gamev1.EntityKind_ENTITY_KIND_CHARACTER ||
		appeared.GetPos().GetX() != at.X || appeared.Facing != 3 ||
		appeared.GetCharacter().GetName() != "Linh" || appeared.GetCharacter().GetHealth() != 9 {
		t.Errorf("an entity that entered cells is told as %v", appeared)
	}
	left := messageOf(t, e.EncodeEvent(0, 2, zonelayerevent.EntityLeftSight{
		EntityID: 8, Owners: []state.SightOwner{state.SightOwnerOfCharacter(5)},
	}), 2).GetEntityDisappeared()
	if left.GetEntityId() != 8 {
		t.Errorf("an entity that left cells is told as %v", left)
	}
	public := messageOf(t, e.EncodeEvent(0, 3, zonelayerevent.CharacterPublicChanged{
		CharacterID: 5, EntityID: 8, Stats: state.CharacterStats{MaxHealth: 70, MaxEnergy: 30},
		Energy: 12,
	}), 3).GetPublicChanged()
	if public.GetEntityId() != 8 || public.GetStats().GetMaxHealth() != 70 ||
		public.GetStats().GetMaxEnergy() != 30 || public.GetEnergy() != 12 {
		t.Errorf("the public stats are told as %v", public)
	}
	group := messageOf(t, e.EncodeEvent(0, 4, zonelayerevent.CharacterGroupChanged{
		CharacterID: 5, GroupID: 2, Stats: state.CharacterStats{SightUnits: 1500},
		Progress: state.CharacterProgress{MajorRealm: 3, MinorRealm: 4, Level: 40},
	}), 4).GetGroupChanged()
	if group.GetCharacterId() != 5 || group.GetGroupId() != 2 ||
		group.GetStats().GetSightUnits() != 1500 ||
		group.GetProgress().GetMajorRealm() != 3 || group.GetProgress().GetMinorRealm() != 4 ||
		group.GetProgress().GetLevel() != 40 {
		t.Errorf("what the group knows is told as %v", group)
	}
	if left := messageOf(t, e.EncodeEvent(0, 5, zonelayerevent.CharacterGroupLeft{
		CharacterID: 5,
	}), 5).GetGroupLeft(); left.GetCharacterId() != 5 {
		t.Errorf("a character that left the group is told as %v", left)
	}
	own := messageOf(t, e.EncodeEvent(0, 6, zonelayerevent.CharacterOwnChanged{
		CharacterID: 5, Stats: state.CharacterStats{SightUnits: 1500, Luck: 3},
		Progress: state.CharacterProgress{SpiritualQi: 65535, Experience: 9},
	}), 6).GetOwnChanged()
	if own.GetStats().GetSightUnits() != 1500 || own.GetStats().GetLuck() != 3 ||
		own.GetProgress().GetSpiritualQi() != 65535 || own.GetProgress().GetExperience() != 9 {
		t.Errorf("what the character knows of itself is told as %v", own)
	}
	changed := messageOf(t, e.EncodeEvent(0, 6, zonelayerevent.CharacterStatChanged{
		CharacterID: 5, Stat: state.StatDodge, Before: 100, After: 600,
	}), 6).GetStatChanged()
	if changed.GetStat() != uint32(state.StatDodge) || changed.GetBefore() != 100 ||
		changed.GetAfter() != 600 {
		t.Errorf("a stat that changed is told as %v", changed)
	}
}

func TestTheStateOfAZonelayerTellsHowFarTheViewerSees(t *testing.T) {
	bytes, err := protobufencoder.Encoder{}.EncodeZoneLayerView(0, zonelayer.ZoneLayerView{
		ZoneID: 2, ViewerCharacterID: 5, ViewerEntityID: 8, ViewerSight: 777,
	})
	if err != nil {
		t.Fatal(err)
	}
	var view gamev1.EngineView
	if err := proto.Unmarshal(bytes, &view); err != nil {
		t.Fatal(err)
	}
	if got := view.GetZonelayer().GetViewerSightUnits(); got != 777 {
		t.Errorf("the viewer sees %d units, want 777", got)
	}
}

func TestASpeciesAndACorpseAreToldToTheClient(t *testing.T) {
	var e protobufencoder.Encoder
	entered := zonelayerevent.CharacterEntered{
		EntityID: 8, CharacterID: 5, Species: state.SpeciesRabbit,
	}
	got := messageOf(t, e.EncodeEvent(0, 1, entered), 1).GetEntityAppeared().GetEntity()
	if got.GetCharacter().GetSpecies() != uint32(state.SpeciesRabbit) {
		t.Errorf("a rabbit that enters is told as the species %d", got.GetCharacter().GetSpecies())
	}
	laid := zonelayerevent.CorpseAppeared{
		EntityID: 9, Kind: state.RabbitCorpseKindID, Pos: state.Vec{X: 5, Y: 6},
	}
	corpse := messageOf(t, e.EncodeEvent(0, 2, laid), 2).GetEntityAppeared().GetEntity()
	isRabbitCorpse := corpse.GetKind() == gamev1.EntityKind_ENTITY_KIND_RABBIT_CORPSE
	if !isRabbitCorpse || corpse.GetEntityId() != 9 || corpse.GetPos().GetX() != 5 {
		t.Errorf("a corpse that is laid is told as %v", corpse)
	}
	deerLaid := zonelayerevent.CorpseAppeared{
		EntityID: 10, Kind: state.DeerCorpseKindID, Pos: state.Vec{X: 7, Y: 8},
	}
	deerCorpse := messageOf(t, e.EncodeEvent(0, 2, deerLaid), 2).GetEntityAppeared().GetEntity()
	if deerCorpse.GetKind() != gamev1.EntityKind_ENTITY_KIND_DEER_CORPSE {
		t.Errorf("the corpse of a deer is told as %v", deerCorpse.GetKind())
	}
	from := messageOf(t, e.EncodeEvent(0, 2, laid), 2).GetEntityAppeared().GetFrom()
	if from.GetX() != 5 || from.GetY() != 6 {
		t.Errorf("a corpse that is laid is told to come from %v, want its own place", from)
	}
	gone := messageOf(t, e.EncodeEvent(0, 3, zonelayerevent.CorpseDisappeared{EntityID: 9}), 3)
	if gone.GetEntityDisappeared().GetEntityId() != 9 {
		t.Errorf("a corpse that is gone is told as %v", gone)
	}
}

func TestTheLookTheRealmAndTheWeaponOfACharacterAreToldToEveryoneWhoSeesIt(t *testing.T) {
	entered := zonelayerevent.CharacterEntered{
		EntityID: 8, CharacterID: 5, LookID: 4, MajorRealm: 2, WeaponItemID: 7,
	}

	var e protobufencoder.Encoder
	detail := messageOf(t, e.EncodeEvent(0, 1, entered), 1).GetEntityAppeared().GetEntity().
		GetCharacter()

	if detail.GetLookId() != 4 || detail.GetMajorRealm() != 2 || detail.GetWeaponItemId() != 7 {
		t.Fatalf("the character is told as %v, want the look 4, the realm 2, the weapon 7",
			detail)
	}
}

func TestTheSkillsOfACharacterAreToldToTheClientByTheirIDAlone(t *testing.T) {
	var e protobufencoder.Encoder
	dragonFlight, _ := action.NewSkill("dragon_flight")
	skills := state.Skills{state.Skill{ID: action.NormalAttackSkillID}, dragonFlight}
	entered := zonelayerevent.CharacterEntered{EntityID: 8, CharacterID: 5, Skills: skills}
	fromEvent := messageOf(t, e.EncodeEvent(0, 1, entered), 1).GetEntityAppeared().GetEntity()
	seen := zonelayerevent.EntityEnteredSight{Entity: state.EntityView{
		ID: 8, Kind: state.CharacterKindID, CharacterID: 5, Skills: skills,
	}}
	fromView := messageOf(t, e.EncodeEvent(0, 2, seen), 2).GetEntityAppeared().GetEntity()
	want := []*gamev1.SkillDetail{
		{SkillId: uint32(action.NormalAttackSkillID)},
		{SkillId: uint32(action.DragonFlightSkillID)},
	}
	for name, entity := range map[string]*gamev1.Entity{"event": fromEvent, "view": fromView} {
		told := entity.GetCharacter().GetSkills()
		if len(told) != len(want) || !proto.Equal(told[0], want[0]) ||
			!proto.Equal(told[1], want[1]) {
			t.Errorf("%s: the skills that are told are %v, want %v", name, told, want)
		}
	}
}

func TestAnActivityIsToldWhenItStartsWhenItEndsAndToWhoeverSeesTheCharacter(t *testing.T) {
	var e protobufencoder.Encoder
	started := messageOf(t, e.EncodeEvent(0, 1, zonelayerevent.ActivityStarted{
		EntityID: 8, Number: 4, Activity: action.DragonFlightChargeActivity{Toward: at}, Facing: 3,
		Milliseconds: 1500,
	}), 1).GetActivityStarted()
	activity := started.GetActivity()
	if started.GetEntityId() != 8 || started.GetFacing() != 3 || activity.GetNumber() != 4 ||
		activity.GetKind() != uint32(action.DragonFlightChargeActivityKindID) ||
		activity.GetMillisecondsLeft() != 1500 {
		t.Errorf("the start of a charge is told as %v", started)
	}

	walk := messageOf(t, e.EncodeEvent(0, 2, zonelayerevent.ActivityStarted{
		EntityID: 8, Number: 5, Activity: action.WalkActivity{},
	}), 2).GetActivityStarted().GetActivity()
	if walk.GetKind() != uint32(action.WalkActivityKindID) || walk.GetMillisecondsLeft() != 0 {
		t.Errorf("a walk is told as %v, want no end", walk)
	}

	ended := messageOf(t, e.EncodeEvent(0, 3, zonelayerevent.ActivityEnded{
		EntityID: 8, Number: 4, Kind: action.DragonFlightChargeActivityKindID,
		Reason: state.ActivityBroken,
	}), 3).GetActivityEnded()
	if ended.GetNumber() != 4 ||
		ended.GetReason() != gamev1.ActivityEndReason_ACTIVITY_END_REASON_BROKEN {
		t.Errorf("a broken charge is told as %v", ended)
	}

	seen := zonelayerevent.EntityEnteredSight{Entity: state.EntityView{
		ID: 8, Kind: state.CharacterKindID, CharacterID: 5,
		Activities: state.ActivityViews{{
			Number: 6, Activity: action.DragonFlightChargeActivity{Toward: to},
			MillisecondsLeft: 900, MillisecondsRun: 600,
		}},
	}}
	activities := messageOf(t, e.EncodeEvent(0, 4, seen), 4).GetEntityAppeared().GetEntity().
		GetCharacter().GetActivities()
	if len(activities) != 1 || activities[0].GetNumber() != 6 ||
		activities[0].GetMillisecondsLeft() != 900 || activities[0].GetMillisecondsRun() != 600 {
		t.Errorf("a character seen while it charges is told with %v", activities)
	}
}

func TestACommandThatAnActivityRefusesIsToldWithTheKindThatRefusedIt(t *testing.T) {
	var e protobufencoder.Encoder
	resolved := messageOf(t, e.EncodeEvent(0, 1, zonelayerevent.CommandResolved{
		CharacterID: 5, Seq: 12, RefusedBy: action.DragonFlightChargeActivityKindID,
	}), 1).GetCommandResolved()
	if resolved.GetSeq() != 12 ||
		resolved.GetRefusedByActivityKind() != uint32(action.DragonFlightChargeActivityKindID) {
		t.Errorf("a refused command is told as %v", resolved)
	}
}
