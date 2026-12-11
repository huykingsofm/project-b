# Human sprites

Status: `built` (decided by the owner on 2026-12-08, from the handover of the designer: one finished character, Nam 1 at 96 pixels, with an action for each state, sixteen headings, a sword that is a layer of its own, and the sitting in meditation).

The sprites that put a person together from layers and a coded pose, and the first handover of three male characters in six tiers, are replaced wholly by one drawn character. A player has one look to choose, and it is drawn that way in the login, in the HUD and in the world: standing, walking, running, attacking, struck, dead, and sitting in meditation. Nothing of the old bodies, tiers, gear sheet or portraits stays.

## Revision: the pair Nam and Nữ of the second handover (2026-12-09)

The owner replaced the four Kiếm tu of ClientDraft (below) with the pair of characters of `clientdraft/tu-tien-huong-nam-review/a1/sprite-nam-nu.zip`. The design of the atlases (a body atlas and an equipped atlas for each action) stays.

- **Looks:** `player.looks` is `nam_1` and `nu_1`; the portrait is the `avatar-2x.png` of each.
- **Cell:** 96 by 96, the foot at (48, 86), the figure 76 pixels high (`restHeight` 76).
- **Headings:** the handover starts at south and turns towards east (`s, sse, se, ese, e, ...`); the atlases are put in the order of the facings of the server (east first, clockwise) when they are made.
- **Actions:** `stand`, `walk` (8 frames, 90 ms), `run` (8 frames, 65 ms), `meditate` (one frame, sitting) and `hurt` (6 frames) as handed over; `punch-down` and `punch-forward` are both `attack` (8 frames, contact at frame 3, 197 ms, so the dragon strike lands at 197 ms and no longer at 150); `fall` is `knockdown` (7 frames, holds the last, ground contact at frame 4). The 2x detail of the knockdown and the one-frame `swing` guard are not used.
- **The sword:** only Nam has one (`sword.png` with a socket for each frame and a layer for each heading). It is drawn into the `atlas-equipped` of each action by the tool that makes the files (behind or over the body as the layer says, its pivot on the socket); `attack`, `knockdown` have none, as the handover says, so their equipped atlas is the body. Nữ has none in the handover, so her equipped atlases are made with the sword and the sockets of Nam, the bodies being of one size; her actions that have no sword (`attack`, `knockdown`) stay the body.
- **Not done:** a sword drawn for Nữ by the designer (hers is Nam's).

## Revision: the four Kiếm tu of ClientDraft (2026-12-08)

The owner chose the characters of ClientDraft over Nam 1. This replaces the single look, the manifest of the designer's rig and the sword as a layer of its own; the rest of the design (the table of states, the rig's foot, gaits by distance) stays.

- **Looks:** `player.looks` is `nam_1`, `nu_1`, `nam_2`, `nu_2`, the four bodies of the wardrobe of ClientDraft (`assets/actor-wardrobe`, original outfit, the jade sword); the login offers the four, with their portraits (`kiem-tu-01` to `04`).
- **Atlases:** the wardrobe atlas has 39 columns (stand 0, walk 1 to 8, run 9 to 16, bare-hand attack 17 to 24, sword swing 25 to 32, hurt 33 to 38), cell 160, foot (80, 114), 16 headings with no mirror. It is cut into the eight actions: `punch-down` is the bare-hand attack (impact frame 4, 192 ms), `punch-forward` the swing (impact frame 3, 144 ms), `fall` is `hurt` with longer last frames, and it holds, `meditate` is the standing frame (ClientDraft has no sitting clip; a designer may draw one). The figure stands 72 pixels high at 1× (`restHeight` 72).
- **The sword:** each action has two atlases, `atlas.body` (no weapon) and `atlas.equipped` (the sword in the hand, baked into the frames); the rig draws the second while the person wears the item of `weaponItem`. The catalog tells `equippedPicture` for each action and `weaponItem` for the look; `weapon.cell`, `weapon.picture`, `weapons` (layers and transforms) are deleted, with `backWeapon` and the atlas of 8 by 2 cells.
- **Files:** `world/configs/character/human/<look>/manifest.json` and `<action>/atlas-body.webp`, `<action>/atlas-equipped.webp`; the portrait is `ui/portrait/<look>`.
- **Not done:** a sitting pose for meditation, and the outfits and the other nine weapons of the wardrobe.

## What the designer handed over

`review/manifest.json` of the set Nam 1 (revision `short-hair`) and its folder `review/short-hair/`; every path of the manifest is counted from `review/`. `clientdraft/` is not in Git, so the manifest and `short-hair/` are what another checkout is given, and the portrait `avatar/nam-1-avatar-south.png`.

| Fact | Value |
|---|---|
| Cell | 160 by 160; the foot at (80, 114); the figure stands 96 pixels high at 1× (`restHeight`) |
| Headings | 16, `directions` in the order of the facings of the server: east first, clockwise on the screen; no mirror |
| Actions | `stand`, `walk`, `run`, `punch-down`, `punch-forward`, `hurt`, `fall`, `meditate` |
| An atlas | for each action, `atlas.body`: a column for each frame from 0 and a row for each heading in the order of `directions`, so `(frames × 160) × (16 × 160)` pixels; an `equipped` atlas with the sword drawn in it is not used |
| An action | `durationsMs` (one for each frame), `loop`, `returnTo`, `holdLastFrame`, `impactFrames`, `events`, and `distancePerCycle` for `walk` (60) and `run` (72) |
| The sword | `weapon.atlas` is 8 columns by 2 rows of cells of `weapon.cell` (80 by 112), the cell of heading h at column h % 8, row h / 8; in every frame `backWeapon` has `layer` (`behindBody` is drawn before the body, under it; `overBody` after it, over it) and `transform` `[a, b, c, d, tx, ty]`, the canvas transform that puts the cell of the sword in the pixels of the cell of the frame |
| Impact | the two punches have `impactFrames` `[2]`, the third frame; they play 4 frames and go back to `stand`. `hurt` goes back to `stand` by `returnTo`; `fall` holds its last frame; `meditate` loops its two frames of a second |
| Portrait | one picture, 512 by 512, for every realm |

## Design

### 1. One look

- `player.looks` is `nam_1`; `look.nam_1.name` is in the text of the world in both languages, and the texts of `nam_2` and `nam_3` are deleted. No state, event or command changes: `CreateCharacter.look_id` stays and the login offers the one look.
- The realm no longer changes the drawing: there is one body for every realm. The realm shows in the ring at the feet and in the realm icon of the HUD.

### 2. Where the art is, and how the art file names it

- The folder of the look is `world/configs/character/human/nam_1/` with `manifest.json` (the designer's file, as it is, in Git) and the pictures that it names as WebP files with the same paths (Git ignores `*.webp`): the body atlas of each action and `short-hair/weapons/atlas-16.webp`. A tool such as `cwebp -lossless` or Pillow makes the WebP from the PNG; the other files of the handover (the `equipped` atlases, the PNG of each frame) are not in the world.
- The art file says for a look `{name, portrait, weaponItem, outfits: [{fromMajorRealm, manifest}]}` (the outfits are in [outfits by realm](realm-outfits.md)): the portrait is the ID of a picture (`ui/portrait/nam_1`), `weaponItem` the item whose wearer is drawn with the sword (`sword`). `gearCell` of an item, the `character/human/gear` sheet, the branch `character/human/` and the six portraits of each look are deleted.
- `worldpush` checks (an error names what is wrong): the cell is square and the foot inside it, `restHeight` is above 0, the headings are the sixteen in order, the sword item is an item of the art, the atlas of the sword is a WebP of 8 by 2 cells, every action named above is there and none else, every atlas is a WebP of `(frames × cell) × (16 × cell)`, every heading has one frame for each time, an action that returns returns to an action, `impactFrames` are frames, a gait has `distancePerCycle`, and every frame has a layer that is known and six numbers of a transform; the portrait is a picture.

### 3. The catalog

- Each atlas is a picture `actor/<look>/<action>`, and the sword `actor/<look>/weapon`; the client loads all nine when the player enters, as it loads the other textures.
- `looks`, by the number of the look, tells `{name, portrait, cell, anchor, restHeight, weapon: {item, picture, cell}, actions}`. An action is `{picture, frames, durationsMs, loop, holdLastFrame, impactMs, distancePerCycle, weapons}`; `impactMs` is the time of the first impact frame, and `weapons` is, for each heading and each frame, `[layer, a, b, c, d, tx, ty]` (layer 0 under the body, 1 over it). The manifest is not sent: the catalog holds 24 KB for the look.

### 4. The rig

- `ActorRig` is a body `Sprite` with the foot (80, 114) on the position of the body, at 1×: the texture is the cell `x = frame × 160`, `y = heading × 160` of the atlas of the action. The heading is the facing of the server as it is (0 to 15). The foot never moves when the heading or the action changes.
- An action plays from the time it began and `durationsMs`: a loop goes round, one that does not stops on its last frame, and the state table puts the person back to `stand` when it ends (`returnTo`). `walk` and `run` play by how far the person goes, as the owner decided before: one turn of the frames is `distancePerCycle` units, each frame weighed by its time, so the feet do not slide at 200 units a second (by the clock, a walk of 720 ms would cover 144 units a cycle, not 60), and the phase is kept when the heading changes.
- The sword is a second `Sprite` with no anchor, only while the person wears the item that the art names: the cell of the sword of the heading, put with `transform` as it is (translated by the foot, since the content has its origin there), drawn first when the layer is `behindBody` and last when `overBody`. A person with no such weapon is drawn from the body atlas alone.
- The ring at the feet stays (colour of the realm), and the outline of a highlighted person is a filter, as before. The name and the health bar are put at `restHeight + 9` and `restHeight + 7` over the foot.

### 5. Which action: a table by state (R0)

One table of small entries, in order of priority, each saying when it holds and which action it plays; a test fails when a state has no entry.

| State (highest first) | Holds when | Action |
|---|---|---|
| corpse | the character is dead | `fall`, holds the last frame; goes back to the table when it lives again |
| struck | a hit landed on it in the last `hurt` length, and it is not dead | `hurt`, once |
| attacking | `swing` began in the last length of the action of its skill | the action of the skill, once: `punch-down` for the normal attack, `punch-forward` for the dragon strike and for a skill with no entry (a table by skill) |
| running | the server says the gait is the run and it moves | `run` |
| walking | it moves | `walk` |
| meditating | it has the activity of seclusion | `meditate`, looped |
| standing | none of the above | `stand`, looped |

- The hit of a skill (the number over the target and the spark) is shown `impactMs` of the action of that skill after its swing begins, so the picture and the blow meet: 190 ms for the normal attack and 150 for the dragon strike. The one hit plays `hurt` as soon as the blow lands. The client of the attacker already plays the swing at the press (R8), and the delay is the client's only.
- A charge (the dragon flight) has no action of its own: the person stands, then punches ahead on the release.

### 6. The login and the HUD

- The login shows the portrait and, large, the `stand` body seen from the south at the cell size; one look is offered, the choice stays a list for another look.
- The avatar of the HUD is the portrait of the look, whatever the realm.

### 7. What is deleted

The tiers (`ActorTiers`, `Catalog.tierOf`, the tier of the rig, the six portraits), the clips and the sockets of the first handover (`ActorClip`, `ActorAtlas`, `corpse`, `armedStand`, `charge`, the hand mask over the sword), the lazy loading and unloading of the atlases (`actorFrame`, `releaseIdleActors`), `gearCell`, `character/human/gear`, the looks `nam_2` and `nam_3` with their art and texts, the realm icons of the login, and the words about them in the docs, in the same change (R6).

## The cases

| Case | Result |
|---|---|
| It stands | `stand`, two frames of 480 ms, by the clock |
| It walks or runs | `walk` or `run` by the distance gone; turning keeps the frame |
| It attacks with the normal attack | `punch-down`, 360 ms, the hit shown at 190 ms |
| It throws the dragons | `punch-forward`, the hit shown at 150 ms |
| It is hit | `hurt`, 260 ms, then `stand` |
| It dies | `fall` and holds its last frame; it stands again if it lives |
| It wears the sword | the sword at the transform of the frame: on the back, under the body or over it |
| It wears no sword | the body alone |
| It meditates | `meditate`, two frames of a second, with "meditating" over its name; a walk or a skill ends it as before |
| The realm changes | the same body; the ring changes |

## Problems found in the handover

- The two punches have no sword in the hand: the sword stays on the back (the layer says if the body hides it). The normal attack was a swing of the sword before, and is now a blow down with the fist.
- Nothing draws a charge, so the dragon flight shows no pose while it charges.
- `distancePerCycle` is 60 and 72 against a game that walks at 200 and runs at 240: by distance the feet touch the ground, and a step is fast (3 turns of the frames a second).
- `review/short-hair/walk/`, `review/stand/` and `review/weapons/` are files of earlier revisions that the manifest no longer names (`walk` is read from `walk-imagegen`, `run` from `run-imagegen`).
- `fall` has the lowest pixels at 127 to 150 (it lies below the foot) and nothing touches the edge of any cell; every body is 94 to 96 pixels high at rest.

## Order

| # | Step |
|---|---|
| 1 | This plan |
| 2 | `tools/worldpush`: the art file, the checks, the `looks` of the catalog, the files in `world/configs/` and the test files |
| 3 | The client: the catalog, the rig, the table of states and of skills, the login and the HUD |
| 4 | Content and clean-up: one look, the words, the old art and the gear deleted, [looks](looks.md), the docs |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- `worldpush`: the catalog of a look (the cell, the foot, the actions, the `impactMs`, the layers and transforms of the sword, the URL of an atlas), and a manifest with a missing action, an action that is none, an atlas of the wrong size or that is not WebP, a time too few, an action to return to that is none, a gait with no distance, a frame with no layer, a sword of another size, a sword item that is none, or a portrait that is none is refused with what is wrong.
- The client: the frame of an action at a time (loop, last frame), the frame of a gait by the distance gone and the phase kept, every state has an entry and the priority, the action of each skill and the default, struck over an attack, the fall holds, the walk wins over the meditation, the login shows the portrait and the body from the south.
- In Chrome: the look in the login, in the HUD and in the world; stand, walk, run, both punches, struck, fall and meditation in the four main headings; the sword on the back under and over the body; the foot stays when the action changes.
