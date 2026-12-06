# Items

Status: `agreed` (approved by the owner on 2026-12-04). Steps 2 to 8 are built (the table of the kinds, the inventory in the zonelayer, the pick-up, delete, split and move, the loot of the rabbit, the protocol; the modifiers and `FinalStats`, the times carried through an exit, the equipment and its look; the slots of skill with learn, stop and move, the passive sample, the usable items with their slots and the pill, `CastSkill` in place of `Attack`; the projectile and dragon flight on the server, the kinds of damage, and the vectors of the flight; the pictures in the bucket and the tables `items` and `skills` of the catalog; on the client, the inventory, the equipment and the slots from the server, the pick-up, the look and the items on the ground; dragon flight on the client, drawn and predicted, one caster for every skill with the auto-repeat of the normal attack, and casting from `Q`–`Y`). It is the sample content of items of phase 9 ([phases.md](phases.md)): items with a table of kinds, an inventory, equipment, the skills that an item teaches (active and passive), items that are used, the stat modifiers behind all of them, a first active skill that flies as a projectile, and a rabbit that drops items at random. Everything named here is an example (R2): a game built on the base replaces the items, the numbers and the skills.

## What there was before this design

| Built | Not built |
|---|---|
| `ItemEntity` on the ground, with `ItemID()`, `Count()` and `Expiry()`; `ZoneLayerItemEntityAddAction` is the only way an item reaches the ground and sets its removal ([item](../../docs/entity/item.md)) | a table of the kinds of item: an `ItemID` is a bare number, and only a test uses one |
| the pick-up: the zonelayer removes the item and sends `WorldCharacterItemAddAction` to the world, which puts it in an inventory of the world (`world.inventory.slots`, one `world.inventory.stack_limit` for every kind) and sends back what does not fit | equipment, modifiers of the stats, items that are used, deleting, splitting or moving what an inventory holds |
| the skills of a character (`state.Skill`), owned in its `Character`, with the normal attack as the only kind ([skill](../../docs/skill.md)) | a skill that the player learns, a passive skill, a cast that aims at a point, a projectile |
| the death of a monster and its corpse ([monster](../../docs/monster.md)) | the loot |
| a HUD with two rows of skill keys, `1`–`6` and `Q`–`Y`, all empty; every picture from the catalog ([art storage](art-storage.md)) | the panels of the equipment and the inventory, the items on the ground, `PickUp` from the client |

## The design

### Where the items are

The inventory, the equipment, the slots of skills and the slots of usable items are in the `Character` of the zonelayer, beside its stats and its skills, and travel with it when it takes an exit. The world holds no inventory. Picking up, equipping, learning, using and deleting are each one action in one engine, with no message: equipping a sword at the tick a character takes an exit would otherwise send the modifier to a zonelayer the character has left ([R12](../rule/r12-one-owner-per-datum.md), changed with this design).

### The kinds of item

A table in `action` (`item_table.go`, the shape of `skill_table.go`): a name in the configuration gives a number (`ItemID`, a register that only grows, never reused), a group, the most that one stack holds, and what the group needs. What an item does is chosen by its group from a table (R0), never by a branch.

| Group | What it has | Stack |
|---|---|---|
| equipment | its slot, its modifiers | 1 |
| active skill | the skill it teaches | 1 |
| passive skill | the skill it teaches, which cannot be cast | 1 |
| usable | what using it does (heal), its cooldown | from its configuration |
| material | nothing | from its configuration |

The sample kinds:

| Group | Name | Slot or effect | Icon (the placeholders below) |
|---|---|---|---|
| equipment | `sword`, `robe`, `hat`, `cape` | weapon, outfit, hat, cape | `ui/icon/item/<name>` |
| equipment | `necklace`, `bracers`, `boots`, `belt` | necklace, bracers, boots, belt | `ui/icon/item/<name>` |
| active skill | `dragon_flight` | the skill "dragon flight" | `ui/icon/item/active-skill-book`, skill `ui/icon/skill/dragon-flight` |
| passive skill | `magic_focus` | `MagicAttack` +10 while learned | `ui/icon/item/passive-skill-book`, skill `ui/icon/skill/magic-focus` |
| usable | `healing_pill` | heals | `ui/icon/item/healing-pill` |
| material | `rabbit_fur` | none | `ui/icon/item/rabbit-fur` |

The names a player reads are in one table of labels of the client, so i18n replaces them later; the code knows only the names above.

### The inventory

- `player.inventory.slots` slots (40). A slot holds a stack: an `InventoryItemID`, an `ItemID` and a count.
- **An `InventoryItemID` names a stack**, counted by the character and never given again. Slots move, so everything that points at an item (a slot of equipment, a slot of skill, a modifier) holds this ID, never the number of a slot. A stack keeps its ID when it moves or grows; a split makes a new one.
- Adding fills the stacks of the kind first, up to the limit of the kind, then empty slots in order; what does not fit is returned.
- Actions: move a stack to another slot (or swap two), split a count off to an empty slot, delete a whole stack. An item that is equipped or that teaches a learned skill cannot be deleted. The client asks before it deletes, since the item is lost.
- The client keeps a grid of a fixed size, with cells of a fixed size, and changes only what a cell holds, from the events of the server.

### Equipment

| Left, top to bottom | Right, top to bottom |
|---|---|
| weapon | necklace |
| outfit | bracers |
| hat | boots |
| cape | belt |

- Equipping moves the item from the inventory to its slot and adds its modifiers; an item already there goes back to the slot the new one left (a swap). Unequipping moves it back and removes its modifiers, and is refused when the inventory is full (the client does not send it).
- The weapon, the hat and the cape change the look: everyone who sees the character is told their `ItemID`s, and the catalog says which cell of `character/human/gear` each draws. With nothing equipped nothing is drawn there. The outfit changes no look until it has art. The body and its colors stay worked out from the ID of the character.

### Modifiers

A modifier changes one stat of a character for as long as it is there: `{ID, Source, Stat, Amount, Kind, ExpiresAtTick, Audience}`.

- `ID` is counted by the character and never given again; `Source` is the `InventoryItemID` of what made it (an equipped item, an item whose skill is learned), or none (a buff). Equipment and skills remove the modifiers of their source; an expiry removes one by its ID. Two swords that both add physical attack are told apart.
- `Kind` is a flat amount or basis points (10,000 is the whole). A temporary change (a buff, a debuff, a skill) is often a share, so it is not added to the stat: the stats a character was given stay as they are, and **`Character.FinalStats()`** works out the stats that the rules use: the stats, plus the flat amounts, times one plus the shares, rounded down and kept in the range of the stat. Every rule that reads a stat (damage, speed, sight, radius, most health) reads the final stats, unless a skill says otherwise. A change that is for good (a level, not built) changes the stats themselves.
- `CharacterOwnChanged`, `CharacterGroupChanged` and `CharacterPublicChanged` tell the final stats, as they tell the stats today. A modifier that is added or removed is told by `CharacterModifierAdded` and `CharacterModifierRemoved` (with the reason: expired or removed), to the audience its kind says (itself, its group or everyone; a table).

**A modifier that ends by itself.** Each zonelayer is an engine with its own tick and its own length of a tick, and an action that is set for a later tick is in the scheduler of the engine that set it.

```
zonelayer A (50 ms a tick)                     zonelayer B (100 ms a tick)
tick 1000  a buff of 10 s; its end is set at A@1200
tick 1100  the character takes the exit  ───►  tick 300  the character enters
tick 1200  the end runs in A: no character      ...      the buff never ends
```

So the expiry is carried with the character, not left in a scheduler:

1. A modifier holds `ExpiresAtTick` in the clock of the zonelayer that holds the character (0 is never).
2. The action that sends the character out turns each expiry into the milliseconds that are left; the action that takes it in turns them into its own ticks, rounded up (so it never ends early), and sets `ZoneLayerCharacterModifierExpireAction{CharacterID, ModifierID}` in its own scheduler. The action left in A finds no character and does nothing. Above: 5,000 ms are left, so the buff ends at B@350.
3. `FinalStats()` leaves out a modifier whose tick has passed, so the stats are right even before the action removes it.

**Cooldowns are carried the same way.** The tick at which a skill is ready again (`readyAtTick` of every skill) and the cooldown of a usable item are turned into the milliseconds left when the character leaves and into ticks of the new zonelayer when it enters, with the same function as the expiry of a modifier. This is the carrying of the cooldowns of phase 10 ([phases.md](phases.md)); keeping them in the store as real time stays with phases 6 and 7.

### Skills that an item teaches

- The normal attack is always the character's, on the key `A`, and is never removed.
- Six slots of skill, on `Q W E R T Y`. Each slot holds the `InventoryItemID` of the item that taught it and the skill (the skill keeps its cooldown, as today).
- **Learning** (from the inventory): the item stays in the inventory, shown dimmed, and its skill goes to the first empty slot; its modifiers are added (activate). With no empty slot it cannot be learned (refused by the server, and the client does not send it). An item that is learned cannot be learned again or deleted, and a skill of a kind that the character has learned cannot be learned from a second item (one skill of each kind, `state.Skills`).
- **Stopping** (on the item in the inventory): its skill leaves its slot and its modifiers are removed (deactivate); the item can then be learned again or deleted.
- A skill can be moved to another slot, or swapped with one; stopping finds its slot by the `InventoryItemID`.
- An active skill is cast and has a cooldown, as the normal attack has. A passive skill cannot be cast (the skill says so, `Castable()` false) and has no cooldown: it only adds its modifiers while it is learned. The sample passive adds 10 to `MagicAttack`.

### Usable items

- Six slots of usable items, on `1`–`6`. A slot holds an `ItemID`, not an item: it shows how many of the kind the inventory holds, uses one from the inventory when its key is pressed, and stays (dimmed) when there are none. The slots are in the `Character`.
- The sample `healing_pill` heals `item.healing_pill.heal`, never above the most health, and the character cannot use another for `item.healing_pill.cooldown_milliseconds`.

### The first active skill: dragon flight

The effect is the "Long kích" of `clientdraft` (`src/dragon-*.js`, the atlas `skill-dragon-flight-0.webp`): two dragons that fly from the caster toward the point it aims at.

- A cast that aims at a point makes a **projectile**, a `SkillEntity` ([skill activities](skill-activities.md)) that flies a stretch at every tick (`ZoneLayerProjectileEntityMoveAction`, an action that sets itself again), from 42 units ahead of the caster to its range, and is removed at the end of it. The two dragons are one projectile.
- At each tick it hits every target whose body the stretch it flew comes within its radius of, **once each**: it goes through them. The damage is the magic attack of the caster times the scale of the skill, less the magic defense of the target.
- The range, the speed, the radius, the scale and the cooldown are the numbers of the skill (`skills.dragon_flight.*`).
- The client predicts it (step 5 of [prediction.md](prediction.md)): it shows a projectile with a temporary ID at once, by the same rule of flight (tested against vectors that Go writes), and the projectile of the server takes it over when `CommandResolved` gives its ID; a refusal makes it vanish.
- The cast becomes one command for every skill: `CastSkill` with the skill and a target, a character or a point; the normal attack goes through it, and `Attack` is removed.

### The loot of a rabbit

- When a monster dies, `ZoneLayerCharacterLootDropAction` throws, for each entry of the table of loot of its species, the random number of the engine (`sim.Context.Rand`, so a replay gives the same loot), and puts what it won on the ground around where it died, not under the corpse, with `ZoneLayerItemEntityAddAction`: `monster.rabbit.loot.<item>.chance_basis_points` and `.count`. A rabbit can drop several items or none. Every group has an entry, so every kind can drop.
- The corpse and the loot come the tick after the death: the monster stands with no health for one tick, then its corpse is laid (and falls over on the client) and the loot is dropped; each item tells where it came from (`EntityAppeared.from`), flies to its place on the client in an arc, and is picked up on the client only once it lands, while the server allows it from the tick after it came.
- An item on the ground lies for `zonelayer.item.expiry_milliseconds`.

### Picking up

- The pick-up stays as it is (an item within `zonelayer.pickup.radius` of the body), and adds to the inventory of the character in the same action. The stack is always taken off, and the clients show it fly into the character (`EntityDisappeared.into_entity_id`). What does not fit, all of it or the rest, is put back with a new entity ID and the time it had left, falling from the character like loot, and the player is told `InventoryFull`: the line of status says so and the button of the inventory turns red and shakes.
- The client: the right mouse on an item walks to it when it is out of reach and then sends `PickUp`; the key `F` (of the client only) does the same for the nearest item within 400 units that the client sees. The client finds the way and sends it, as for an attack.

### The protocol

Pre-alpha, changed as it is ([R15](../rule/r15-versioned-data-formats.md)).

| Client | Fields |
|---|---|
| `DeleteItem`, `EquipItem`, `UseItem`, `LearnSkill`, `UnlearnSkill` | the `InventoryItemID` |
| `MoveItem` | the `InventoryItemID`, the slot it goes to |
| `SplitItem` | the `InventoryItemID`, the count, the empty slot |
| `UnequipItem` | the slot of the equipment |
| `MoveSkillSlot` | the slot it leaves, the slot it goes to |
| `SetUsableItemSlot` | the slot, the `ItemID` (0 empties it) |
| `CastSkill` | the skill, and a character or a point |

The server tells, privately to the character, the whole of each slot that changed (of the inventory, the equipment, the skills, the usable items), so an event that is applied twice gives the same result; the view of the zonelayer holds the same for the viewer. Everyone who sees a character is told the `ItemID`s of its weapon, hat and cape in its `CharacterDetail`. The projectile appears, moves and disappears like the other entities.

### The pictures

- The placeholder icons are taken from the pictures of `clientdraft` (none is drawn): the sword, the two items that teach a skill, the pill and the fur from `assets/item-loot.zip` (the icon with the frame of its tier), the picture of an item on the ground of each group from the same, the icons of dragon flight and of the passive sample from `skill-lab/avatars` (55 and 49), the cape from its cell of the gear, and the other equipment, which has no picture there, from `assets/hud/ben-lieu-combat/icons/`. They are put in `world/configs/ui/icon/item/<name>`, `ui/icon/item-ground/<group>` and `ui/icon/skill/<name>`, each with its ID in the art file, and the sheet of the dragons as `effect/skill/dragon-flight`, with its frames (each a rectangle of any size and where it is drawn) in the art file. When the owner draws an item, the file of its ID is replaced.
- The art file names, for each item by the name that the configuration calls it by, its icon, its picture on the ground and, for the weapon, the hat and the cape, its cell of the gear, and, for each skill that has one, its icon. The catalog gets the tables `items` and `skills`, by `ItemID` and `SkillID`, built by `tools/worldpush` from those names; in a world with an art file, an item with no pictures is refused, as a species with no atlas is.
- They are pushed to the bucket with `tools/worldpush` and checked with `-verify`; development keeps the catalog of `worldpush -local`.

## Order of the work

Each step is one pull request, passing `make ci` and `make client-ci`.

| # | Step |
|---|---|
| 1 | This design in the plan; R12 and the decisions changed |
| 2 | Server: the table of the kinds, the inventory in the `Character` with `InventoryItemID` (the inventory of the world removed), the stack of each kind, the pick-up in one action, delete, split and move, the loot of the rabbit, the protocol and the view |
| 3 | Server: the modifiers and `FinalStats()`, the expiry and the cooldowns carried through an exit, the equipment and its look |
| 4 | Server: the slots of skill (learn, stop, move), the passive sample, the usable items and their slots, `CastSkill` |
| 5 | Server: the projectile and dragon flight, with the vectors of its flight |
| 6 | The pictures: the placeholder icons and the atlas of the dragons, the table `items` of the catalog, pushed and verified |
| 7 | Client: the inventory, the equipment and the slots from the server, the pick-up (right mouse, `F`), the look, the items on the ground |
| 8 | Client: dragon flight drawn and predicted, and the integration test |

## Tests

- A table of cases for each action: a pick-up in and out of reach and with a full inventory; the limit of a kind; an `InventoryItemID` kept by a move and new after a split; deleting an equipped or a learned item refused; learning with six skills refused, and learning a learned item refused; stopping finds the slot after the skill moved; equipping swaps, unequipping with a full inventory refused; a modifier removed by its source; a modifier that expires, and a cooldown that is right, after an exit to a zonelayer with another length of tick; `FinalStats` with the passive (+10); a pill never heals above the most; the loot by the random number (a replay keeps the hash); a projectile hits each target once.
- The R13 test for the new parts of a `Character`; the replay of a fight keeps the hash; the benchmarks of the new actions.
- The flight of a projectile: vectors that Go writes and the client replays.
- In the browser: a rabbit dies and drops, the drop is picked up (right mouse and `F`), the sword is equipped and drawn, dragon flight is learned into `Q` and cast, moved and stopped, the passive shows magic attack +10, a pill is used with `1`, a stack is split, moved and deleted.

## Choices of the owner

| Choice | Decided (2026-12-04) |
|---|---|
| Who holds the items of a character | its `Character` in the zonelayer, with the equipment and the slots; the world holds none |
| The size of the inventory | 40 slots |
| How much a stack holds | a limit of each kind; 1 for equipment and for an item that teaches a skill |
| How an item is pointed at | an `InventoryItemID` of each stack, since slots move |
| The look | the weapon, the hat and the cape; the outfit when it has art |
| How the equipment changes the stats | modifiers with an ID and a source, and the final stats worked out from them; the stats themselves stay |
| A modifier that ends by itself | its expiry carried as the time left through an exit, and set again in the new zonelayer |
| The cooldowns through an exit | carried the same way, now |
| The slots | `A` the normal attack; `Q`–`Y` six skills; `1`–`6` six usable items, which point at a kind |
| Learning | the item stays in the inventory, dimmed, and its skill takes the first empty slot; none empty, none learned; stopping frees the slot, and the item can then be learned again or deleted |
| A passive skill | cannot be cast, has no cooldown, adds its modifiers while learned |
| Dragon flight | a projectile that flies a stretch each tick, goes through, hits each target once, and is predicted by the client |
| The loot | a chance and a count for each kind, thrown on their own |
| Deleting | the whole stack, after the client asks; splitting and moving are allowed |
| Picking up | the right mouse, and `F` for the nearest within 400 units that the client sees |
| How the client knows the kinds of item | the server tells them in the view of the world (group, slot of the equipment, skill), from the table of the items (2026-12-05) |
| Opening the panels | `B`, and a button over the slots (2026-12-05) |
| Casting from `Q`–`Y` | with dragon flight in step 8, where the attack of the client becomes one caster for every skill; step 7 shows, moves and unlearns (2026-12-05) |
| The pictures | the icons of `clientdraft` as placeholders, each item with an ID of its own, in the bucket |

The sample numbers (the modifiers of each item, the heal and the cooldown of the pill, the chances, the numbers of dragon flight) are proposed with step 2, and the owner sets them. Proposed with step 2, in the world files: 40 slots; a stack of 20 pills and of 99 furs; an item on the ground for 60 s; a rabbit drops each piece of equipment at 5 percent, each skill item at 3 percent, a pill at 20 percent, and 2 furs at 50 percent. Proposed with step 3: the sword 10 physical attack, the robe 10 physical defense, the hat 5 magic defense, the cape 5 dodge, the necklace 5 magic attack, the bracers 5 accuracy, the boots 5 percent of the speed, the belt 50 most health (`item.<name>.modifiers`). Proposed with step 4: the passive skill 10 magic attack (`item.magic_focus.modifiers`), the pill heals 50 and waits 5 s (`item.healing_pill.heal`, `.cooldown_milliseconds`). Proposed with step 5: dragon flight 443 units of range from 42, a radius of 42, 406 units a second (from the art), 150 percent of the magic attack, and 3 s of cooldown (`player.skill.dragon_flight.*`). The rest comes with the steps that use them.
