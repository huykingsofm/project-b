# Looks

Status: `agreed` (decided by the owner on 2026-12-06).

A player chooses the look of their character once, when it is made. The server keeps it. What a character looks like is its look, and its realm shows in the ring at its feet. Of what it wears, only the weapon is drawn.

## What there is today

| Where | What |
|---|---|
| `client/src/render/actorRig.ts` | the person is drawn from the atlas of the action that its state plays, in its heading ([human sprites](human-sprites.md)): one male look, eight actions, sixteen headings; the server knows none of it |
| `client/src/ui/hud.ts` | the avatar is the portrait of the look, `ui/portrait/<look>` |
| `publicEquipmentSlotCount` (`server/game/sim/action/equipment_slot.go`) | the weapon, the hat and the cape are told to everyone who sees the character (`CharacterDetail.look`), and the client draws them on the body |
| the progress | the realm of a character is told only to it and its group |

## Design

### 1. The looks are content

- The configuration of the world lists the looks that a player can choose: `player.looks`, a list of names, like `player.skills`. The number of a look is its place in the list, from 1; 0 is none.
- A look is a thing of the content of the kind `look` (`look.<name>.name` in the text of the world), so the client is told the looks and their names in the view of the world, as the items and the skills are.
- The art of a look is in the art file, by its name, as the art of an item is: `looks: [{name, portrait, weaponItem, outfits: [{fromMajorRealm, manifest}]}]`. `portrait` is the picture of the avatar; `weaponItem` the item whose wearer is drawn with the sword; each outfit is drawn from its major realm until the next outfit begins, and its `manifest` tells the atlas of each action ([human sprites](human-sprites.md), [outfits by realm](realm-outfits.md)). The first outfit is from major realm 0.

### 2. The server keeps the look

- `Character` (zonelayer and hidden) holds `LookID`, a number of `player.looks`. It is in the encoding of the character, its hash and its clone (R13).
- `CreateCharacter{name, group_id, look_id}`. The world refuses a look that is not in `player.looks` with `REFUSAL_REASON_BAD_LOOK`, and `gatewaygame` checks it before, as it checks the name.
- `CharacterDetail` tells `look_id` and `major_realm` to everyone who sees the character: the body is worked out from the look, and the ring from the realm. Nothing changes the realm today; when a breakthrough is built, it tells `PublicChanged` with the new realm.
- Old states are not read (pre-alpha, R15): the data directories of development are deleted.

### 3. Only the weapon is drawn

- `publicEquipmentSlotCount` is the weapon alone, so `CharacterDetail.look` and `PublicChanged.look` are renamed `weapon_item_id`: the kind of the weapon, 0 for none.
- The client draws no hat and no cape on the body. The hat and the cape stay items in the equipment, which change the stats.

### 4. The client

- `actorRig.ts` takes the look and the realm that the server tells: the atlases are the ones of the look, the avatar is its portrait, and the ring at the feet comes from the realm.
- The login form shows the looks to choose from, each as its avatar. The one chosen is shown large, with its standing body.
- A form of a new character with no look chosen takes the first.

## The cases

| Case | Result |
|---|---|
| A guest chooses a look | `CreateCharacter.look_id`; everyone sees its body, and its avatar is in the HUD |
| A look that is not in the list | `BAD_LOOK` from the gateway, and from the world too |
| The configuration has no `player.looks` | the world does not start: a player could make no character |
| A character wears a hat | the hat changes its stats; it is not drawn |

## Order

| # | Step |
|---|---|
| 1 | This plan |
| 2 | Server: `player.looks`, the content kind `look`, `LookID` of a character, `CreateCharacter.look_id`, `BAD_LOOK`, `look_id` and `major_realm` in `CharacterDetail`, the weapon alone in place of the look |
| 3 | Client: the art of the looks, the body and the avatar from the look, the ring from the realm, the choice on the form, no hat and no cape drawn |

Both steps are one pull request, passing `make ci` and `make client-ci`.

## Tests

- The world: a character is made with its look; a look that is not in the list is refused; `LookID` survives the encoding, the clone and the hash (R13).
- `gatewaygame`: `BAD_LOOK`.
- The encoder: `look_id`, `major_realm` and `weapon_item_id` of a character.
- The client: the body and the avatar of a look; the choice is sent in `CreateCharacter`.
- In Chrome: choose a look, see it on the body and in the HUD, and in a second tab as another player.
