# Item on the ground

`entity.ItemEntity`. Implements `state.Entity`. Held in the state of a zonelayer. A stack of one kind of item; it leaves the ground when picked up or when its expiry ends.

## Data and methods

The fields are private; the item is a value, made with `NewItemEntity(id, pos, itemID, count, expiry)`.

| Method | Returns | Meaning |
|---|---|---|
| `ID()` | `EntityID` | the number the zonelayer counted |
| `KindID()` | `KindID` | `ItemKindID` |
| `Position()` | `Vec` | position, in units |
| `Radius()` | `int32` | radius, in units |
| `BoundingBox()` | `Rect` | the square of side `2*Radius` around `Position` |
| `ItemID()` | `ItemID` | the kind of item |
| `Count()` | `uint32` | how many lie together |
| `Expiry()` | `uint64` | the tick of its removal; 0 never; a stack that is put on the ground again keeps the tick of the stack it came from |
| `MovedTo(pos)` | `Entity` | the same stack at another position |

- Hash: common part, then item, count, expiry.
- Written as the number the zonelayer counted (not the whole ID), the position, the radius, the item, the count and the expiry.

## State methods (zonelayer)

| Method | Effect | Events |
|---|---|---|
| `AddItemEntity(itemID, count, at, from, expiry)` (`expiry` is the tick of its removal) | puts a stack on the ground with a new entity ID; returns the ID; `from` is only told, not kept (`at` for a stack put down where it lies) | `ItemAppeared` |
| `RemoveItemEntity(id)`, `RemoveItemEntityInto(id, pickedBy)` | takes the stack off the ground, picked by the entity (0: by none) | `ItemDisappeared` |
| `ItemEntityByID(id)` | the stack | |

## Life of an item

1. On the ground: [`ZoneLayerItemEntityAddAction`](../action/zonelayer.md#zonelayeritementityaddaction), which calls `AddItemEntity` and sets the removal; every place that puts an item on the ground goes through it.
   The loot of a monster that died comes this way ([monster](../monster.md#loot)).
2. Picked up: [`ZoneLayerCharacterItemPickupAction`](../action/zonelayer.md#zonelayercharacteritempickupaction) takes it off the ground and puts it in the inventory of the character in the same action.
3. What does not fit, all of it or the rest of a stack, falls again: [`ZoneLayerItemEntityAddAction`](../action/zonelayer.md#zonelayeritementityaddaction) with the same kind and position, the count left and the time that the item had left, a new entity ID, from where the character stands; the character is told `CharacterInventoryFull`. The stack is always taken off first (`ItemDisappeared` with the entity of the character, `PickedBy`), for the clients to show it fly into the character.
4. Expiry ends: [`ZoneLayerItemEntityRemoveAction`](../action/zonelayer.md#zonelayeritementityremoveaction) takes it off the ground if it is still there.

## Kinds

`action/item_table.go`: a name in the configuration gives an `ItemID` (`action/item_id.go`, a register that only grows) and a group, and the group chooses what the kind does (R0). Sample content (R2): [items](../../plan/en/items.md).

| Group | Kinds | Items in a slot |
|---|---|---|
| equipment | `sword`, `robe`, `hat`, `cape`, `necklace`, `bracers`, `boots`, `belt` | 1 |
| active skill | `dragon_flight` | 1 |
| passive skill | `magic_focus` | 1 |
| usable | `healing_pill` | `item.<name>.stack_limit` |
| material | `rabbit_fur` | `item.<name>.stack_limit` |

- `ItemIDByName(name)` gives the kind of a name of the configuration; a stack limit that the configuration does not give is 1, with a line in the log.
- An item on the ground of a number that is no kind is not picked up.
- An active or a passive skill item teaches the skill of its own name ([below](#skills-and-items-that-are-used)); a usable item does what its entry names (`itemUse`, `action/item_use.go`).

## Equipment

| Slot | Number | Kind of the sample | Seen by everyone |
|---|---|---|---|
| weapon | 0 | `sword` | yes |
| hat | 1 | `hat` | yes |
| cape | 2 | `cape` | yes |
| outfit | 3 | `robe` | no, until it has art |
| necklace, bracers, boots, belt | 4 to 7 | `necklace`, `bracers`, `boots`, `belt` | no |

- `item.<name>.modifiers`: a list of `{"stat": "<a stat of player.stats>", "amount": <a whole number>, "kind": "flat" | "basis_points"}` (`flat` when left out). A list that is not valid, or none, gives no modifier, with a line in the log.
- Wearing and taking off: [actions](../action/zonelayer.md#zonelayercharacteritemequipaction), [character](character.md#equipment-and-modifiers). A worn item is not in the inventory, so it cannot be deleted, split or moved.
- The sample numbers (the world files): the sword 10 physical attack, the robe 10 physical defense, the hat 5 magic defense, the cape 5 percent dodge (500 basis points), the necklace 5 magic attack, the bracers 5 percent accuracy (500 basis points), the boots 5 percent of the speed (500 basis points), the belt 50 most health.

## Skills and items that are used

- **Learning:** a skill item stays in the inventory, and its skill goes to the first empty of the 6 slots of the skills of a person (Q to Y; `SkillSlot`: the `InventoryItemID` of the stack and the kind of skill), with the modifiers of `item.<name>.modifiers` for as long as it is learned. The skill itself, with its cooldown, is in the skills of the character (R12). Learning is refused when no slot is empty, the stack already taught a skill, or the character owns a skill of the kind. A learned stack cannot be deleted; unlearning (from whichever slot the skill was moved to) takes the skill and the modifiers away.
- **A passive skill** (`magic_focus`) is not cast (`SkillCastable` false) and has no cooldown: it is its modifiers.
- **Using:** the 6 slots of the items that a person uses (1 to 6) each name a kind (`ItemID`, 0 for none); the items stay in the inventory. A use takes one item off a stack, does what the kind does, and the kind waits `item.<name>.cooldown_milliseconds` (kept in the character by kind, carried through an exit as the skills are). The sample pill heals `item.healing_pill.heal`, never above the most health.
- The slots and the cooldowns are told to the character alone (`CharacterSkillSlotChanged`, `CharacterUsableItemSlotChanged`, `CharacterItemCooldownStarted`), and are in its view (`OwnSkillSlots`, `OwnUsableItemSlots`, `OwnItemCooldowns`). Actions: [learn](../action/zonelayer.md#zonelayercharacterskilllearnaction), [use](../action/zonelayer.md#zonelayercharacteritemuseaction).
- The sample numbers (the world files): the passive skill 10 magic attack; the pill heals 50 and waits 5 s.

## Inventory

Not an entity: held in the `Character` of the zonelayer (`zonelayer.Inventory`), and travels with it through an exit ([character](character.md)).

| Config | Meaning |
|---|---|
| `player.inventory.slots` | slots of a person (40); a monster has none |
| `item.<name>.stack_limit` | items of a usable or material kind in a slot |
| `zonelayer.item.expiry_milliseconds` | how long the loot of a monster lies on the ground |
| `zonelayer.loot.spread_units` | how far apart the items of one death lie (24) |

- A slot is empty, or holds a stack: an `InventoryItemID`, an `ItemID` and a count. The `InventoryItemID` is counted by the character and never given again: a stack keeps it when it moves or grows, a split makes a new one. Whatever points at an item of the inventory holds this ID, not the index of a slot.
- `AddItemToCharacter` fills the stacks of the kind first, then empty slots in order (each gets a new ID); returns what did not fit. `Inventory.RoomFor(itemID, limit)` is how many fit.
- `DeleteCharacterInventoryItem` (a whole stack, lost; refused for a stack that taught a skill that the character has), `SplitCharacterInventoryItem` (to an empty slot), `MoveCharacterInventoryItem` (a swap): [actions](../action/zonelayer.md#zonelayercharacteritemdeleteaction).
- Each slot that changes is told to the character alone as `CharacterInventorySlotChanged`, with the whole slot; the view of the zonelayer holds the slots of the viewer (`OwnInventory`).
