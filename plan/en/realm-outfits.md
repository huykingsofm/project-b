# Outfits by realm

Status: `agreed` (approved by the owner on 2026-12-10: the first breakthrough, from a mortal to major realm 1, changes the outfit).

## Revision: an outfit for each major realm (2026-12-11)

The designer handed over the outfits of the other four realms in the same format as the Qi Refining one, for a male and a female character: Foundation Building (`bon-canh-gioi/hoat-anh/truc-co/`), Golden Core (`kim-dan/`), Nascent Soul (`nguyen-anh/`) and Spirit Transformation (`hoa-than/`), with the Qi Refining outfit from `thanh-lam-luyen-khi/full/`. The five are made by `tools/outfitpack` into `world/configs/character/human/<look>/<luyen-khi | truc-co | kim-dan | nguyen-anh | hoa-than>/`, and `nam_1` and `nu_1` have an outfit from each major realm, 1 to 5, beside the one of realm 0. Nothing else changes: the same cell, foot, headings and actions, so no code needs a change.

## Context

The look of a person is chosen once, when the character is made, and it is the same body for every realm; the realm shows only in the ring at the feet ([looks](looks.md), [human sprites](human-sprites.md)). The designer handed over the outfit of the Qi Refining realm for a male and a female character (`clientdraft/so-tay-tu-tien/nhan-vat/thanh-lam-luyen-khi/full/`): 16 headings, the eight actions of today (`stand`, `walk`, `run`, `punch-forward`, `punch-down`, `hurt`, `fall`, `meditate`), cell 96 by 96, the foot at (48, 86), the figure 76 pixels high (the same as `nam_1` and `nu_1`), an extra 2x `detail` atlas for each action, and a sword that is not baked into the atlases: `weapon` (one shared `sword.png`) with, for each action, heading and frame, the socket `[x, y]`, its angle, and the heading's layer (`behind-body` or `over-body`, with `weaponOcclusionY` for the part of the blade that the body hides).

## Issue

1. A character that goes up to the Qi Refining realm should change its outfit, and today nothing in the art depends on the realm. Example: a mortal `nam_1` breaks through to major realm 1; the world still draws the mortal body.
2. The new outfit is a second set of atlases for the same male or female body, and the next realms will bring more. A look must be able to have an outfit for each realm without a case for each (R0).
3. The sword of the new set is data (sockets and angles), not pixels in an `equipped` atlas as in the handover that the game reads now.
4. `nam_original` is dropped by the owner.

## Solution

### 1. An outfit is the art of a look from a major realm on

- The art file says for a look `outfits: [{fromMajorRealm, manifest}]`, sorted by `fromMajorRealm`; the first (0) is the manifest the look has today. A person is drawn with the last outfit whose `fromMajorRealm` is not above its major realm, so a realm with no outfit of its own keeps the one below.
- The server is not changed: `CharacterDetail.look_id` and `major_realm` are already told to everyone who sees the character, and a breakthrough already tells `PublicChanged` with the new realm. The change of the drawing is the client's, the moment it sees the new realm.
- The portrait (the avatar of the HUD and the book) stays one for the look, as the owner decided.

### 2. The looks

- `nam_original` is deleted (its art, its text, its portrait, its entry in `player.looks`). `player.looks` is `nam_1` and `nu_1`; the male outfit of the Qi Refining realm is the outfit from major realm 1 of `nam_1`, and the female one of `nu_1`.

### 3. The sword

- The tool that makes the files bakes the sword into `atlas-equipped` of each action as it does today, from the sockets, the angles, the layers and the occlusion line of the manifest (the shared `sword.png`, pivot (48, 48), `mountGapWorld` 11.5): the client keeps drawing the body atlas or the equipped one, and learns nothing of sockets. The 2x `detail` atlases are not used by the game (as the 2x of the knockdown before).
- The bare-hand punches show the sword on the back, as the handover says.

### 4. The client

- `Catalog.lookArt(lookId, majorRealm)` gives the art of the outfit; `ActorRig` is made again when the outfit that its realm picks changes (the ring already follows the realm). The login shows the outfit of realm 0.

### 5. Files

- `world/configs/character/human/<look>/<fromMajorRealm>/manifest.json` and the atlases (WebP, not in Git), or the manifest of today for realm 0 moved the same way; `worldpush` checks each outfit as it checks a look now, and that `fromMajorRealm` is sorted, begins at 0 and is a major realm of the cultivation.

## The cases

| Case | Result |
|---|---|
| A mortal | the outfit of realm 0, as today |
| A mortal breaks through to the Qi Refining realm | whoever sees it draws it in the Qi Refining outfit as soon as `PublicChanged` arrives; its stance, heading, action and frame are kept |
| A realm with no outfit of its own (none today: every major realm has one) | the outfit of the realm below |
| A breakthrough that fails | no change |
| A character that is made later at a higher realm | drawn in the outfit of its realm at once |

## Order

| # | Step |
|---|---|
| 1 | This plan |
| 2 | The tool that makes the files from the handover (the sword baked in), the art file, `worldpush` checks, the files in `world/configs/` |
| 3 | The client: the catalog by realm, the rig made again |
| 4 | Delete `nam_original`, the docs, [looks](looks.md) and [human sprites](human-sprites.md) |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- `worldpush`: outfits sorted, beginning at 0, with a manifest that is a good look; one that is not is refused with what is wrong.
- The client: the outfit of each realm, a realm with no outfit takes the one below, the rig is made again when the realm changes and the action and frame stay.
- The baker: the sword is behind or over the body by the layer, and the occluded part is cut at the line.
- In Chrome: break through from a mortal to the Qi Refining realm and see the outfit change on the body, in a second tab too.

## Decided

- the first breakthrough, from a mortal to the Qi Refining realm (major realm 1), changes the outfit;
- the 2x `detail` atlases are not shipped now.
