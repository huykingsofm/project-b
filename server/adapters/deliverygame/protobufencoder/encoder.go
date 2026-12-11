// Package protobufencoder writes what this game tells a client in the protocol of proto/game/v1:
// the events of the zonelayers, the zones and the world, and the state that each of them gives.
package protobufencoder

import (
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/sim"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zoneevent "github.com/huykingsofm/project-b/server/game/sim/state/zone/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	sharedtext "github.com/huykingsofm/project-b/shared/text"
)

var _ deliverygame.ClientEncoder = Encoder{}

// Encoder is the ClientEncoder of the game that writes the protocol. ItemKinds are the kinds of
// item and ContentThings the things of the content with their properties, which the view of the
// world tells; the caller does not change them afterwards.
type Encoder struct {
	ItemKinds     []state.ItemKind
	ContentThings []sharedtext.ContentThing
}

// EncodeEvent writes the event as a game.v1.ServerMessage, inside the entry of a frame of the
// transport: a transport.v1.EventBatch that holds that event alone, whose bytes are the field
// events of any EventBatch, so the gateway joins the entries of a block as they are. It gives no
// bytes for an event that a client is never told.
func (Encoder) EncodeEvent(_ sim.StateID, number uint32, event sim.Event) []byte {
	message := serverMessageOf(event)
	if message == nil {
		return nil
	}
	body, err := proto.Marshal(message)
	if err != nil {
		return nil
	}
	entry, err := proto.Marshal(&transportv1.EventBatch{
		Events: []*transportv1.Event{{Number: number, Message: body}},
	})
	if err != nil {
		return nil
	}
	return entry
}

// EncodeZoneLayerView writes the state of a zonelayer as a game.v1.EngineView.
func (Encoder) EncodeZoneLayerView(
	_ sim.StateID, view zonelayer.ZoneLayerView,
) ([]byte, error) {
	entities := make([]*gamev1.Entity, 0, len(view.Entities))
	for _, entityView := range view.Entities {
		entities = append(entities, entityOf(entityView))
	}
	message := &gamev1.ZoneLayerView{
		ZoneId:            uint64(view.ZoneID),
		ViewerCharacterId: uint64(view.ViewerCharacterID),
		ViewerEntityId:    uint64(view.ViewerEntityID),
		ViewerSightUnits:  view.ViewerSight,
		Entities:          entities,
	}
	if view.ViewerCharacterID != 0 {
		message.OwnStats, message.OwnProgress = statsOf(view.OwnStats), progressOf(view.OwnProgress)
		for _, member := range view.GroupMembers {
			message.GroupMembers = append(message.GroupMembers, &gamev1.GroupMember{
				CharacterId: uint64(member.CharacterID), Stats: statsOf(member.Stats),
				Progress: progressOf(member.Progress),
			})
		}
		message.OwnInventory = make([]*gamev1.InventorySlot, 0, len(view.OwnInventory))
		for _, slot := range view.OwnInventory {
			message.OwnInventory = append(message.OwnInventory, inventorySlotOf(
				slot.InventoryItemID(), slot.ItemID(), slot.Count(),
			))
		}
		message.OwnEquipment = make([]*gamev1.InventorySlot, 0, len(view.OwnEquipment))
		for _, slot := range view.OwnEquipment {
			message.OwnEquipment = append(message.OwnEquipment, inventorySlotOf(
				slot.InventoryItemID(), slot.ItemID(), slot.Count(),
			))
		}
		for _, owned := range view.OwnModifiers {
			message.OwnModifiers = append(
				message.OwnModifiers, modifierOf(owned.Modifier, owned.MillisecondsLeft),
			)
		}
		ownSlotsOf(message, view)
	}
	return proto.Marshal(&gamev1.EngineView{Body: &gamev1.EngineView_Zonelayer{Zonelayer: message}})
}

// EncodeZoneView writes the state of a zone as a game.v1.EngineView.
func (Encoder) EncodeZoneView(_ sim.StateID, view zone.ZoneView) ([]byte, error) {
	exits := make([]*gamev1.Exit, 0, len(view.Exits))
	for _, exit := range view.Exits {
		exits = append(exits, exitOf(exit.ID, exit.Area, exit.ToZoneID, exit.Arrival))
	}
	terrain := make([]*gamev1.Terrain, 0, len(view.Terrain))
	for _, ground := range view.Terrain {
		terrain = append(terrain, &gamev1.Terrain{Kind: uint32(ground.Kind), Cells: ground.Bits})
	}
	return proto.Marshal(&gamev1.EngineView{Body: &gamev1.EngineView_Zone{
		Zone: &gamev1.ZoneView{
			TickPeriodMs: view.TickMs,
			WidthCells:   uint32(view.WidthCells),
			HeightCells:  uint32(view.HeightCells),
			Walls:        view.Walls,
			Exits:        exits,
			Terrain:      terrain,
		},
	}})
}

// EncodeWorldView writes the state of the world as a game.v1.EngineView, with the kinds of item,
// the things of the content, and the character of the viewer.
func (encoder Encoder) EncodeWorldView(_ sim.StateID, view world.WorldView) ([]byte, error) {
	kinds := make([]*gamev1.ItemKind, 0, len(encoder.ItemKinds))
	for _, kind := range encoder.ItemKinds {
		kinds = append(kinds, &gamev1.ItemKind{
			ItemId: uint32(kind.ItemID), Group: gamev1.ItemGroup(kind.Group),
			EquipmentSlotIndex: uint32(kind.EquipmentSlot), SkillId: uint32(kind.SkillID),
			PillLevel: uint32(kind.PillLevel),
		})
	}
	return proto.Marshal(&gamev1.EngineView{Body: &gamev1.EngineView_World{
		World: &gamev1.WorldView{
			ItemKinds: kinds, Content: contentViewOf(encoder.ContentThings),
			OwnCharacterId: uint64(view.OwnCharacterID),
		},
	}})
}

// serverMessageOf is the message of an event, and nil for an event that a client is never told.
func serverMessageOf(event sim.Event) *gamev1.ServerMessage {
	switch e := event.(type) {
	case zonelayerevent.CharacterEntered:
		return appeared(&gamev1.Entity{
			EntityId: uint64(e.EntityID), Kind: gamev1.EntityKind_ENTITY_KIND_CHARACTER,
			Pos: vecOf(e.Pos), Radius: e.Radius, Facing: uint32(e.Facing),
			Detail: &gamev1.Entity_Character{Character: &gamev1.CharacterDetail{
				CharacterId: uint64(e.CharacterID), Name: text(e.Name),
				Health: e.Health, Energy: e.Energy, Species: uint32(e.Species),
				FormId: uint32(e.Form), Stamina: e.Stamina, Gait: gaitOf(e.Gait),
				Skills:  skillDetailsOf(e.Skills),
				GroupId: uint64(e.Group.ID), SharesSight: e.Group.IsSharing(),
				Stats: statsOf(e.Stats), WeaponItemId: uint32(e.WeaponItemID),
				LookId: uint32(e.LookID), MajorRealm: uint32(e.MajorRealm),
			}},
		})
	case zonelayerevent.CorpseAppeared:
		return appearedFrom(
			entityOf(state.EntityView{ID: e.EntityID, Kind: e.Kind, Pos: e.Pos}), vecOf(e.Pos),
		)
	case zonelayerevent.CorpseDisappeared:
		return disappeared(e.EntityID, e.At)
	case zonelayerevent.SkillEntityAppeared:
		return appeared(entityOf(e.Entity))
	case zonelayerevent.SkillEntityDisappeared:
		return disappeared(e.EntityID, e.At)
	case zonelayerevent.ItemAppeared:
		item := &gamev1.Entity{
			EntityId: uint64(e.EntityID), Kind: gamev1.EntityKind_ENTITY_KIND_ITEM,
			Pos: vecOf(e.Pos),
			Detail: &gamev1.Entity_Item{Item: &gamev1.ItemDetail{
				ItemId: uint32(e.ItemID), Count: e.Count,
			}},
		}
		if e.From == e.Pos {
			return appeared(item)
		}
		return appearedFrom(item, vecOf(e.From))
	case zonelayerevent.StaticEntityAppeared:
		return appeared(&gamev1.Entity{
			EntityId: uint64(e.EntityID), Kind: gamev1.EntityKind_ENTITY_KIND_STATIC,
			Pos:    vecOf(e.Spec.Origin),
			Detail: &gamev1.Entity_Static{Static: staticDetail(e.Spec)},
		})
	case zonelayerevent.StaticEntityChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_StaticChanged{
			StaticChanged: &gamev1.StaticChanged{
				EntityId: uint64(e.EntityID), Static: staticDetail(e.Spec),
			},
		}}
	case zonelayerevent.EntityEnteredSight:
		return appeared(entityOf(e.Entity))
	case zonelayerevent.EntityLeftSight:
		return disappeared(e.EntityID, state.Vec{})
	case zonelayerevent.CharacterPublicChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_PublicChanged{
			PublicChanged: &gamev1.PublicChanged{
				EntityId: uint64(e.EntityID), Stats: statsOf(e.Stats), Energy: e.Energy,
				WeaponItemId: uint32(e.WeaponItemID), FormId: uint32(e.Form),
				MajorRealm: uint32(e.MajorRealm),
			},
		}}
	case zonelayerevent.CharacterGaitChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_GaitChanged{
			GaitChanged: &gamev1.GaitChanged{
				EntityId: uint64(e.EntityID), Gait: gaitOf(e.Gait),
			},
		}}
	case zonelayerevent.CharacterStaminaChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_StaminaChanged{
			StaminaChanged: &gamev1.StaminaChanged{
				EntityId: uint64(e.EntityID), Stamina: e.Stamina,
			},
		}}
	case zonelayerevent.CharacterGroupChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_GroupChanged{
			GroupChanged: &gamev1.GroupChanged{
				CharacterId: uint64(e.CharacterID), GroupId: uint64(e.GroupID),
				Stats: statsOf(e.Stats), Progress: progressOf(e.Progress),
			},
		}}
	case zonelayerevent.CharacterGroupLeft:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_GroupLeft{
			GroupLeft: &gamev1.GroupLeft{CharacterId: uint64(e.CharacterID)},
		}}
	case zonelayerevent.CharacterOwnChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_OwnChanged{
			OwnChanged: &gamev1.OwnChanged{
				Stats: statsOf(e.Stats), Progress: progressOf(e.Progress),
			},
		}}
	case zonelayerevent.CharacterStatChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_StatChanged{
			StatChanged: &gamev1.StatChanged{
				Stat: uint32(e.Stat), Before: e.Before, After: e.After,
			},
		}}
	case zonelayerevent.CharacterInventorySlotChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_InventorySlotChanged{
			InventorySlotChanged: &gamev1.InventorySlotChanged{
				SlotIndex: e.SlotIndex,
				Slot:      inventorySlotOf(e.InventoryItemID, e.ItemID, e.Count),
			},
		}}
	case zonelayerevent.CharacterEquipmentSlotChanged:
		count := uint32(0)
		if e.InventoryItemID != 0 {
			count = 1
		}
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_EquipmentSlotChanged{
			EquipmentSlotChanged: &gamev1.EquipmentSlotChanged{
				SlotIndex: e.SlotIndex,
				Slot:      inventorySlotOf(e.InventoryItemID, e.ItemID, count),
			},
		}}
	case zonelayerevent.CharacterSkillSlotChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_SkillSlotChanged{
			SkillSlotChanged: &gamev1.SkillSlotChanged{
				SlotIndex: e.SlotIndex, Slot: &gamev1.SkillSlot{
					InventoryItemId: uint64(e.InventoryItemID), Skill: skillDetailOf(e.Skill),
				},
			},
		}}
	case zonelayerevent.CharacterUsableItemSlotChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_UsableItemSlotChanged{
			UsableItemSlotChanged: &gamev1.UsableItemSlotChanged{
				SlotIndex: e.SlotIndex, ItemId: uint32(e.ItemID),
			},
		}}
	case zonelayerevent.CharacterItemCooldownStarted:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_ItemCooldownStarted{
			ItemCooldownStarted: &gamev1.ItemCooldownStarted{Cooldown: &gamev1.ItemCooldown{
				ItemId: uint32(e.ItemID), MillisecondsLeft: e.Milliseconds,
			}},
		}}
	case zonelayerevent.CharacterBreakthroughResult:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_BreakthroughResult{
			BreakthroughResult: &gamev1.BreakthroughResult{
				Success: e.Success, CooldownMillisecondsLeft: e.Milliseconds,
			},
		}}
	case zonelayerevent.CharacterEffectShown:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_CharacterEffect{
			CharacterEffect: &gamev1.CharacterEffect{
				EntityId: uint64(e.EntityID), Kind: gamev1.CharacterEffectKind(e.Kind),
			},
		}}
	case zonelayerevent.CharacterSaid:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_Said{Said: &gamev1.Said{
			EntityId: uint64(e.EntityID), Kind: gamev1.BubbleKind(e.Kind), Variant: e.Variant,
		}}}
	case zonelayerevent.CharacterRespawnScheduled:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_RespawnScheduled{
			RespawnScheduled: &gamev1.RespawnScheduled{MillisecondsLeft: e.Milliseconds},
		}}
	case zonelayerevent.CharacterSkillCooldownStarted:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_SkillCooldownStarted{
			SkillCooldownStarted: &gamev1.SkillCooldownStarted{Cooldown: &gamev1.SkillCooldown{
				SkillId: uint32(e.SkillID), MillisecondsLeft: e.Milliseconds,
			}},
		}}
	case zonelayerevent.CharacterModifierAdded:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_ModifierAdded{
			ModifierAdded: &gamev1.ModifierAdded{
				CharacterId: uint64(e.CharacterID),
				Modifier:    modifierOf(e.Modifier, e.MillisecondsLeft),
			},
		}}
	case zonelayerevent.CharacterModifierRemoved:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_ModifierRemoved{
			ModifierRemoved: &gamev1.ModifierRemoved{
				CharacterId: uint64(e.CharacterID), ModifierId: uint64(e.ModifierID),
				Reason: modifierRemovalReasons[e.Reason],
			},
		}}
	case zonelayerevent.StaticEntityRemoved:
		return disappeared(e.EntityID, e.Box.Min)
	case zonelayerevent.CharacterLeft:
		return disappeared(e.EntityID, e.At)
	case zonelayerevent.ItemDisappeared:
		message := disappeared(e.EntityID, e.At)
		message.GetEntityDisappeared().IntoEntityId = uint64(e.PickedBy)
		return message
	case zonelayerevent.CharacterInventoryFull:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_InventoryFull{
			InventoryFull: &gamev1.InventoryFull{},
		}}
	case zonelayerevent.EntityMoved:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityMoved{
			EntityMoved: &gamev1.EntityMoved{
				EntityId: uint64(e.EntityID), From: vecOf(e.From), Path: vecsOf(e.Path),
				Facing: uint32(e.Facing),
			},
		}}
	case zonelayerevent.CommandResolved:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_CommandResolved{
			CommandResolved: &gamev1.CommandResolved{
				Seq: e.Seq, EntityIds: entityIDsOf(e.EntityIDs),
				RefusedByActivityKind: uint32(e.RefusedBy),
			},
		}}
	case zonelayerevent.ActivityStarted:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_ActivityStarted{
			ActivityStarted: &gamev1.ActivityStarted{
				EntityId: uint64(e.EntityID), Facing: uint32(e.Facing),
				Activity: activityOf(state.ActivityView{
					Number: e.Number, Activity: e.Activity, MillisecondsLeft: e.Milliseconds,
				}),
			},
		}}
	case zonelayerevent.ActivityEnded:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_ActivityEnded{
			ActivityEnded: &gamev1.ActivityEnded{
				EntityId: uint64(e.EntityID), Number: e.Number, Kind: uint32(e.Kind),
				Reason: activityEndReasons[e.Reason],
			},
		}}
	case zonelayerevent.AttackStarted:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_AttackStarted{
			AttackStarted: &gamev1.AttackStarted{
				AttackerEntityId: uint64(e.AttackerID), TargetEntityId: uint64(e.TargetID),
				Facing: uint32(e.Facing), Hit: e.Hit,
			},
		}}
	case zonelayerevent.EntityHealthChanged:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_HealthChanged{
			HealthChanged: &gamev1.HealthChanged{
				EntityId: uint64(e.EntityID), Change: e.Change, Health: e.Health,
				SkillId: uint32(e.SkillID), Regen: e.Regen,
			},
		}}
	case zonelayerevent.EntityDied:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDied{
			EntityDied: &gamev1.EntityDied{EntityId: uint64(e.EntityID), At: vecOf(e.At)},
		}}
	case zonelayerevent.ChatMessageSent:
		return chatMessage(gamev1.ChatScope_CHAT_SCOPE_ZONELAYER, e.FromID, e.Text, e.SentAtUnixMs)
	case zoneevent.ChatMessageSent:
		return chatMessage(gamev1.ChatScope_CHAT_SCOPE_ZONE, e.FromID, e.Text, e.SentAtUnixMs)
	case zoneevent.ExitAdded:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_ExitAdded{
			ExitAdded: &gamev1.ExitAdded{
				Exit: exitOf(e.EntityID, e.Area, e.ToZoneID, e.Arrival),
			},
		}}
	case worldevent.PlayerCharacterCreated:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_PlayerCharacterCreated{
			PlayerCharacterCreated: &gamev1.PlayerCharacterCreated{
				CharacterId: uint64(e.CharacterID), Name: text(e.Name),
			},
		}}
	case worldevent.PrivateChatMessageSent:
		return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_PrivateChatMessage{
			PrivateChatMessage: &gamev1.PrivateChatMessage{
				FromPlayerId: uint64(e.FromID), ToPlayerId: uint64(e.ToID),
				Text: text(e.Text), SentAtUnixMs: e.SentAtUnixMs,
			},
		}}
	}
	return nil
}

func appeared(entity *gamev1.Entity) *gamev1.ServerMessage {
	return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityAppeared{
		EntityAppeared: &gamev1.EntityAppeared{Entity: entity},
	}}
}

// appearedFrom tells an entity that was just made by something that happened at a point: the
// client shows it come from there.
func appearedFrom(entity *gamev1.Entity, from *gamev1.Vec) *gamev1.ServerMessage {
	return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityAppeared{
		EntityAppeared: &gamev1.EntityAppeared{Entity: entity, From: from},
	}}
}

// staticDetail is what a viewer is told of a static entity.
func staticDetail(spec state.StaticSpec) *gamev1.StaticDetail {
	cells := make([]uint32, 0, 2*len(spec.Collision))
	for _, o := range spec.Collision {
		cells = append(cells, uint32(o.DX), uint32(o.DY))
	}
	return &gamev1.StaticDetail{
		TypeId: uint32(spec.TypeID), WidthCells: uint32(spec.Width),
		HeightCells: uint32(spec.Height), ScalePermille: uint32(spec.Scale), Collision: cells,
	}
}

func disappeared(id state.EntityID, at state.Vec) *gamev1.ServerMessage {
	return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_EntityDisappeared{
		EntityDisappeared: &gamev1.EntityDisappeared{EntityId: uint64(id), At: vecOf(at)},
	}}
}

func chatMessage(
	scope gamev1.ChatScope, from state.CharacterID, words string, sentAtUnixMs uint64,
) *gamev1.ServerMessage {
	return &gamev1.ServerMessage{Body: &gamev1.ServerMessage_ChatMessage{
		ChatMessage: &gamev1.ChatMessage{
			Scope: scope, FromCharacterId: uint64(from), Text: text(words),
			SentAtUnixMs: sentAtUnixMs,
		},
	}}
}

// inventorySlotOf is a slot of an inventory in the protocol.
func inventorySlotOf(
	inventoryItemID state.InventoryItemID, itemID state.ItemID, count uint32,
) *gamev1.InventorySlot {
	return &gamev1.InventorySlot{
		InventoryItemId: uint64(inventoryItemID), ItemId: uint32(itemID), Count: count,
	}
}

// modifierKinds and modifierRemovalReasons are the kinds of modifier and the reasons of a removal
// in the protocol.
var (
	modifierKinds = map[state.ModifierKind]gamev1.ModifierKind{
		state.FlatModifierKind:        gamev1.ModifierKind_MODIFIER_KIND_FLAT,
		state.BasisPointsModifierKind: gamev1.ModifierKind_MODIFIER_KIND_BASIS_POINTS,
	}
	modifierRemovalReasons = map[zonelayerevent.ModifierRemovalReason]gamev1.ModifierRemovalReason{
		zonelayerevent.ModifierExpired: gamev1.
			ModifierRemovalReason_MODIFIER_REMOVAL_REASON_EXPIRED,
		zonelayerevent.ModifierRemovedBySource: gamev1.
			ModifierRemovalReason_MODIFIER_REMOVAL_REASON_REMOVED_BY_SOURCE,
	}
)

// activityEndReasons are the reasons that an activity ends in the protocol.
var activityEndReasons = map[state.ActivityEndReason]gamev1.ActivityEndReason{
	state.ActivityFinished: gamev1.ActivityEndReason_ACTIVITY_END_REASON_FINISHED,
	state.ActivityBroken:   gamev1.ActivityEndReason_ACTIVITY_END_REASON_BROKEN,
}

// modifierOf is a modifier in the protocol, with the milliseconds left before it ends.
func modifierOf(modifier state.Modifier, millisecondsLeft uint64) *gamev1.Modifier {
	return &gamev1.Modifier{
		ModifierId: uint64(modifier.ID), SourceInventoryItemId: uint64(modifier.Source),
		Stat: uint32(modifier.Stat), Amount: modifier.Amount, Kind: modifierKinds[modifier.Kind],
		MillisecondsLeft: millisecondsLeft,
	}
}

// statsOf is the stats of a character in the protocol.
func statsOf(stats state.CharacterStats) *gamev1.CharacterStats {
	return &gamev1.CharacterStats{
		MaxHealth:                 stats.MaxHealth,
		MaxEnergy:                 stats.MaxEnergy,
		PhysicalAttack:            stats.PhysicalAttack,
		MagicAttack:               stats.MagicAttack,
		PhysicalDefense:           stats.PhysicalDefense,
		MagicDefense:              stats.MagicDefense,
		CriticalRateBasisPoints:   stats.CriticalRateBasisPoints,
		CriticalDamageBasisPoints: stats.CriticalDamageBasisPoints,
		Accuracy:                  stats.Accuracy,
		Dodge:                     stats.Dodge,
		WalkSpeedPerSecond:        stats.WalkSpeedPerSecond,
		SightUnits:                stats.SightUnits,
		Radius:                    stats.Radius,
		Enlightenment:             stats.Enlightenment,
		Luck:                      stats.Luck,
		RunSpeedBonusPerSecond:    stats.RunSpeedBonusPerSecond,
		MaxStamina:                stats.MaxStamina,
		Visibility:                uint32(stats.Visibility),
	}
}

func progressOf(progress state.CharacterProgress) *gamev1.CharacterProgress {
	return &gamev1.CharacterProgress{
		SpiritualQi:          uint32(progress.SpiritualQi),
		MajorRealm:           uint32(progress.MajorRealm),
		MinorRealm:           uint32(progress.MinorRealm),
		Experience:           uint32(progress.Experience),
		Level:                progress.Level,
		PotentialPoints:      progress.PotentialPoints,
		PotentialSpentPoints: progress.PotentialSpentPoints,
		PotentialAdded:       statsOf(progress.PotentialAdded),
	}
}

// entityOf is an entity of a view: the same as the one that an event tells of when it appears.
func entityOf(view state.EntityView) *gamev1.Entity {
	entity := &gamev1.Entity{
		EntityId: uint64(view.ID), Pos: vecOf(view.Pos), Radius: view.Radius,
	}
	switch view.Kind {
	case state.CharacterKindID:
		entity.Kind = gamev1.EntityKind_ENTITY_KIND_CHARACTER
		entity.Facing = uint32(view.Facing)
		entity.Detail = &gamev1.Entity_Character{Character: &gamev1.CharacterDetail{
			CharacterId: uint64(view.CharacterID), Name: text(view.Name),
			Health: view.Health, Energy: view.Energy, Species: uint32(view.Species),
			FormId: uint32(view.Form), Stamina: view.Stamina, Gait: gaitOf(view.Gait),
			Skills:  skillDetailsOf(view.Skills),
			GroupId: uint64(view.Group), SharesSight: view.SharesSight, Stats: statsOf(view.Stats),
			WeaponItemId: uint32(view.WeaponItemID), LookId: uint32(view.LookID),
			MajorRealm: uint32(view.MajorRealm), Activities: activitiesOf(view.Activities),
		}}
	case state.RabbitCorpseKindID:
		entity.Kind = gamev1.EntityKind_ENTITY_KIND_RABBIT_CORPSE
	case state.DeerCorpseKindID:
		entity.Kind = gamev1.EntityKind_ENTITY_KIND_DEER_CORPSE
	case state.StaticKindID:
		entity.Kind = gamev1.EntityKind_ENTITY_KIND_STATIC
		entity.Detail = &gamev1.Entity_Static{
			Static: staticDetail(view.Static),
		}
	case state.ItemKindID:
		entity.Kind = gamev1.EntityKind_ENTITY_KIND_ITEM
		entity.Detail = &gamev1.Entity_Item{Item: &gamev1.ItemDetail{
			ItemId: uint32(view.ItemID), Count: view.Count,
		}}
	case state.SkillEntityKindID:
		entity.Kind = gamev1.EntityKind_ENTITY_KIND_SKILL_ENTITY
		entity.Detail = &gamev1.Entity_SkillEntity{SkillEntity: skillEntityOf(view)}
	}
	return entity
}

func exitOf(id state.EntityID, area state.Rect, to sim.StateID, arrival state.Vec) *gamev1.Exit {
	return &gamev1.Exit{
		EntityId: uint64(id),
		Area:     &gamev1.Rect{Min: vecOf(area.Min), Max: vecOf(area.Max)},
		ToZoneId: uint64(to),
		Arrival:  vecOf(arrival),
	}
}

func vecOf(vec state.Vec) *gamev1.Vec { return &gamev1.Vec{X: vec.X, Y: vec.Y} }

func entityIDsOf(ids []state.EntityID) []uint64 {
	out := make([]uint64, len(ids))
	for i, id := range ids {
		out[i] = uint64(id)
	}
	return out
}

func vecsOf(vs []state.Vec) []*gamev1.Vec {
	out := make([]*gamev1.Vec, len(vs))
	for i, v := range vs {
		out[i] = vecOf(v)
	}
	return out
}

// text is what a client reads as text: a string of the protocol holds valid UTF-8 only, and what a
// player wrote may not be.
func text(s string) string { return strings.ToValidUTF8(s, "�") }

// ownSlotsOf adds to a view the slots of the skills and of the items that the character of the
// viewer uses, and the kinds of item that it cannot use yet.
func ownSlotsOf(message *gamev1.ZoneLayerView, view zonelayer.ZoneLayerView) {
	for _, slot := range view.OwnSkillSlots {
		message.OwnSkillSlots = append(message.OwnSkillSlots, &gamev1.SkillSlot{
			InventoryItemId: uint64(slot.InventoryItemID), Skill: skillDetailOf(slot.Skill),
		})
	}
	for _, itemID := range view.OwnUsableItemSlots {
		message.OwnUsableItemSlots = append(message.OwnUsableItemSlots, uint32(itemID))
	}
	for _, cooldown := range view.OwnItemCooldowns {
		message.OwnItemCooldowns = append(message.OwnItemCooldowns, &gamev1.ItemCooldown{
			ItemId: uint32(cooldown.ItemID), MillisecondsLeft: cooldown.MillisecondsLeft,
		})
	}
	message.OwnBreakthroughMillisecondsLeft = view.OwnBreakthroughMillisecondsLeft
	for _, cooldown := range view.OwnSkillCooldowns {
		message.OwnSkillCooldowns = append(message.OwnSkillCooldowns, &gamev1.SkillCooldown{
			SkillId: uint32(cooldown.SkillID), MillisecondsLeft: cooldown.MillisecondsLeft,
		})
	}
}

// contentViewOf is the things of the content as the protocol writes them.
func contentViewOf(things []sharedtext.ContentThing) *gamev1.ContentView {
	view := &gamev1.ContentView{Things: make([]*gamev1.ContentThing, 0, len(things))}
	for _, thing := range things {
		properties := make([]*gamev1.ContentProperty, 0, len(thing.Properties))
		for _, property := range thing.Properties {
			properties = append(properties, &gamev1.ContentProperty{
				Name: property.Name, Value: textValueOf(property.Value), Shown: property.Shown,
			})
		}
		view.Things = append(view.Things, &gamev1.ContentThing{
			Kind: thing.Kind, Number: thing.Number, Name: thing.Name, Properties: properties,
		})
	}
	return view
}

// textOf is a Text as the protocol writes it.
func textOf(inside sharedtext.Text) *gamev1.Text {
	params := make([]*gamev1.TextParam, 0, len(inside.Params))
	for _, param := range inside.Params {
		params = append(params, &gamev1.TextParam{
			Name: param.Name, Value: textValueOf(param.Value),
		})
	}
	return &gamev1.Text{Key: inside.Key, Params: params}
}

// textValueOf is a value of a Text or of a property as the protocol writes it, by its kind; a
// value of no kind is an empty one.
func textValueOf(value sharedtext.Value) *gamev1.TextValue {
	switch value.Kind() {
	case sharedtext.RawValueKind:
		return &gamev1.TextValue{Value: &gamev1.TextValue_Raw{Raw: value.RawWord()}}
	case sharedtext.QuantityValueKind:
		return &gamev1.TextValue{Value: &gamev1.TextValue_Quantity{Quantity: &gamev1.Quantity{
			Amount: value.Amount(), Unit: value.Unit(),
		}}}
	case sharedtext.ThingValueKind:
		return &gamev1.TextValue{Value: &gamev1.TextValue_Thing{Thing: &gamev1.TextThing{
			Kind: value.ThingKind(), Name: value.ThingName(),
		}}}
	case sharedtext.TextValueKind:
		return &gamev1.TextValue{Value: &gamev1.TextValue_Text{Text: textOf(value.NestedText())}}
	}
	return &gamev1.TextValue{}
}

// gaitOf is the gait of the protocol.
func gaitOf(gait state.Gait) gamev1.Gait {
	if gait == state.GaitRun {
		return gamev1.Gait_GAIT_RUN
	}
	return gamev1.Gait_GAIT_WALK
}
