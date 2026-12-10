# Auto config: what the auto goes after and what it picks up

Status: `pending approval` (decided by the owner on 2026-12-07 in questions and answers; nothing is open).

The auto becomes a tab of the settings. The button on the screen only turns the auto on and off (no menu that drops down). In the tab the player says **whom** the auto goes after (a bitmask, which replaces the three modes) and **what** it picks up (a bitmask of the groups of item, a switch to skip the skill books that the character already has, and a box for what comes first). The server picks up: the auto walks to a wanted item that lies in reach and takes it, as it goes after a target.

## What there is today

| Where | What |
|---|---|
| `AutoKind` (`OFF`, `NORMAL`, `COMBAT`, `AGGRESSIVE`) in `SetAuto` | the three modes of the menu; the server turns each into `state.AutoTargetKinds` (`AutoTargetsNormal`, `AutoTargetsCombat`, `AutoTargetsAggressive`) |
| `state.AutoTargetKinds` | `TargetOtherGroups`, `TargetMonsters`, `TargetPlayers`: a bitmask, but `TargetOtherGroups` is a filter of the people, not a kind, so the three bits cannot be chosen freely |
| `ZoneLayerCharacterAutoModeRunAction` | goes after a target and attacks; walks about its patrol range; picks up nothing |
| `ZoneLayerCharacterItemPickupAction` | takes an item that is within `zonelayer.pickup.radius`, by the command of the player; a pick-up command turns the auto off |
| `client/src/app/auto.ts`, `ui/autoButton.ts` | the state of the auto, the modes, and the button with its menu (▾) |
| `ui/settingsPanel.ts` | the tabs `general`, `control`, `keys`, `sound` |
| item groups (`items.md`) | equipment, active skill, passive skill, usable (the pills), material |

## The design

### 1. The choices

The auto has three choices, all kept by the client (in the storage of the browser, the way the mode is kept today) and sent to the server with each `SetAuto`:

| Choice | Form | Boxes in the tab |
|---|---|---|
| Targets | `AutoTargetKinds` bitmask | monsters; people of another group or of none; people of its own group |
| Pick up | `AutoPickupGroups` bitmask | equipment; skill books (the active ones and the passive ones are one box); usable (the pills); materials |
| Skip skill books it has | one switch | on: not to pick up a skill book whose skill the character already has |
| Items first | one box | on: an item is walked to before a target is gone after |

The default is monsters, every group picked up, the skill-book switch on, and items first off.

- **The targets are three kinds, not a kind and a filter.** `TargetMonsters`, `TargetOtherGroupPlayers` (a person of another group, or of none: group 0 is the same group as no one) and `TargetOwnGroupPlayers`. A character is a target when the kind that it is is chosen. The three old modes are three sums of them: peaceful is monsters; combat is monsters and the people of another group; frenzy is all three. (`TargetOtherGroups` and `TargetPlayers` go; R6, no shim.)
- **The groups of item are the groups of the table of the kinds.** The bit of a group is in a table of the package `action` (`autoPickupGroupBits`, R0): equipment, active skill and passive skill each have one, and the two skill groups share the bit of the skill books. A new group is a new entry.
- **"Skip skill books it has"** is for the two skill groups only: a book is not picked up when the inventory holds a stack of it or the skill it teaches is already learned. Equipment and the other groups have no such switch: they are picked up whatever the character has.

### 2. The protocol

`SetAuto` is `{ bool on = 1; uint32 target_kinds = 2; uint32 pickup_groups = 3; bool skip_owned_skill_books = 4; bool items_first = 5; }`; the enum `AutoKind` goes. Off does not need the kinds, but they are told anyway (the message is one shape). While the auto is on, a new `SetAuto` changes the choices in place: the home, the focus and the round stay. The command is `ZoneLayerCharacterAutoModeSetCommand{CharacterID, On, TargetKinds, PickupGroups, SkipOwnedSkillBooks, ItemsFirst}`.

The server keeps the choices in `state.AutoMode` (`TargetKinds`, `PickupGroups`, `SkipOwnedSkillBooks`, `ItemsFirst`), a value (R13). A monster has `PickupGroups` 0, from its configuration (nothing to add to the world file). The commands that steer the character still begin with the auto turned off; the pick-up of the auto is an action of the plan, not a command, so it does not turn the auto off.

### 3. What the auto does with an item

At each reaction, in `ZoneLayerCharacterAutoModeRunAction`, after the focus is dropped or kept (steps 3 and 4 of today):

- **Items first off (the default):** with a focus (a target) it fights as today; with no focus it goes to an item. **Items first on:** the nearest wanted item is the first thing, and a target is gone after only when no wanted item is in reach.
- **The item focus:** when it goes to an item, the nearest item that the character wants, within its sight and the activity range of its home, becomes the **pick-up focus** (`AutoMode.ItemFocus`, an item entity). The character walks toward it by `TileMap.FindPath`, to the pick-up radius from it, and when it is within the radius a `ZoneLayerCharacterItemPickupAction` is added to the plan. An item that lies where there is no way is let go.
- **A wanted item** is one of a chosen group, that the inventory has room for (`Inventory.RoomFor`, so an auto with a full inventory does not walk after what falls again), and, for a skill book, that is not skipped by the switch.
- With items first off, a target that comes into the engage range while the character walks to an item takes the focus and the walk to the item is dropped.
- With neither, it walks about as today.

### 4. The client

- `Auto` keeps `on`, `targets`, `pickupGroups`, `skipOwnedSkillBooks`, `itemsFirst`; the choices are kept in the storage of the browser. `toggle` and each change of a choice send `SetAuto` (a change while off is only kept).
- `AutoButton` loses the opener, the menu and the modes. It shows one picture, on or off: `ui/auto` and `ui/auto-off` (the art `ui/auto/peaceful` and `-off` renamed; the pictures of the other two modes go to the unused art).
- A tab `auto` in the settings: a heading and three boxes for the targets, a heading and four boxes for the pick-up, the switch, and the box of items first. The words are in the tables of labels of the client, in English and in Vietnamese.
- The orders that steer the character still turn the auto off, as today.

### 5. What stays out

- The choice of a kind of item inside a group (the sword and not the robe): the owner chose the groups only.
- A limit of how many of a kind to keep.
- The auto of the offline character.

## Order of the work

| Step | What |
|---|---|
| 1 | State: the three kinds of target, `AutoPickupGroups`, `AutoMode` with the choices and `ItemFocus`; the table of the group bits |
| 2 | Actions and commands: the set action with the choices, the run action with the item focus, the pick-up inside it |
| 3 | The protocol and the gateway: `SetAuto`, `buf generate`, the encoder |
| 4 | The client: `Auto`, the button, the tab, the texts, the art ids |
| 5 | The docs (`docs/monster.md`, `docs/action/zonelayer.md`, `docs/gateway.md`, `docs/client.md`), the plan index and the roadmap |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- The bits of the targets: each kind alone, a person in no group, a person of its own group.
- The run action: an item of a chosen group is walked to and picked up; an item of a group that is not chosen is left; no room, a skill book that it has (in the inventory, a learned skill) with the switch on and off, and equipment that it wears, which is still picked up; a target takes the focus from an item with items first off, and loses to the item with it on; an item out of the range of its home; no way to it.
- The set action: the choices change in place while the auto is on; the home and the round are kept; a monster is not given a pick-up.
- A replay picks up the same items.
- The client: the choices are kept and sent; a toggle and a change send one message each; the button has no menu; the tab shows and changes the boxes.
- In Chrome: turn the auto on with equipment only and see it pass the pills; with the switch on, see it pass a skill book that it has but pick up a second sword.

## Decided

- Items first is a box of the tab, off by default.
- The default picks up every group, skips the skill books it has, and goes after monsters.
- The two skill groups are one box; the switch is for skill books only.
- The three kinds of target replace the old two bits.
- The button uses the picture of the peaceful mode until a picture of the auto is drawn.
