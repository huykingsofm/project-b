# Human sprites

Status: `built` (decided by the owner on 2026-12-06; the review is open) (proposed 2026-12-06 from the handover of the designer: three male characters, drawn in every pose, six tiers and sixteen headings). The designer then took the sword out of the atlases and gave it back as a layer with a socket for each frame (the handover was replaced in place on 2026-12-06, 22:50). Decided by the owner on 2026-12-06: `walk` and `run` are played by distance, `combo` stays unused, and the portraits are the ones of the handover.

The sprites that put a person together from layers and a coded pose are replaced wholly by three drawn characters (Nam 1, 2 and 3). A player chooses one of the three when the character is made, and it is drawn that way in the login, in the HUD and in the world: standing, walking, running, attacking, charging, struck and dead. Nothing of the old body, gear, pose or portraits stays.

## What there is today

| Where | What |
|---|---|
| `render/characterRig.ts`, `pose.ts`, `bodyLayout.ts` | a person is a body of 9 views (7 mirrored) cut into legs and torso, with the weapon of the gear sheet in the hand; its motion is a pose that code works out (`feet`, `lift`, `lean`, `swing`) |
| `render/appearance.ts` | the cell of a look for a realm in the 20 cells of `character/human/body/<view>`; the size grows with the realm (`REALM_GROWTH`) and a ring at the feet has the colour of the realm |
| `render/directions.ts` | 16 headings from 9 views and a mirror (used by the rabbit and the pig too) |
| `character/human/gear` and `ItemArt.gearCell` | the cell of the gear sheet that the weapon, the hat and the cape draw |
| `player.looks` (20 names), `look.<name>.name` | the looks of the content; the art file says for each its portrait and its `bodies` (a cell for each realm) |
| `ui/portrait/style-<row>-base-<column>` | 20 portraits for the avatar of the HUD and of the login |
| `tools/worldpush/worldart/looks.go`, `catalog.go` | check the looks and write `looks` of the catalog |
| the server | tells `look_id`, `major_realm`, the gait (`running`), the swing of a cast, a hit (`struckAt`), `dead`, the activities of a caster and `weaponItemId`; it knows no picture |

## What the designer handed over

Three folders under `clientdraft/assets/actor-review/mortal-nam/` (`ban-giao-nam-1`, `-2`, `-3`), each a `manifest.json` (700 KB: every atlas has its own clips and sockets) and an `atlas/<realm>/<heading>.webp`, and the portraits in `avatar-nam/`.

| Fact | Value |
|---|---|
| Tiers | 6, in this order: `mortal`, `qi-refining`, `foundation`, `golden-core`, `nascent-soul`, `spirit-transformation`; the six major realms of the server, 0 to 5 (the HUD has the same six) |
| Headings | 16, `headingOrder` is the facing of the server: east first, clockwise on the screen; one atlas for each, no mirror |
| Atlases | 96 for each look, 288 in all, about 110 MB (340 to 420 KB each) |
| Portraits | `avatar-nam/<nam-1, nam-2, nam-3>/<tier>.png`: a round head and shoulders of each tier, 256 by 256, and `chi-dau.png` (the head alone); 7 for each look, 21 in all, 2 MB |
| Cell | 160 by 160, the foot at (80, 114), drawn at 2/3 |
| One atlas | a row for each clip; 8 rows; `walk` 0, `run` 1, `attack` 2, `hurt` 3, `corpse` 4, `stand` and `armedStand` 5 (one frame each, columns 0 and 1), `charge` 6, `combo` 7 |
| A clip | `row`, `column`, `frames`, `durationsMs` (one for each frame), `loop`, `end` (`stand`, `armedStand` or `hold`), `holdFrame`; `attack` has `impactFrame` 3 and `impactMs` 144; `walk` and `run` have `stride` (96 and 72 units); `corpse` has `settleMs` and `pose` |
| The weapon | the atlases hold no sword. `weapon` says `id` `sword`, `mode` `runtime`, the picture (`prodAtlas` is `character/human/gear`, `prodCell` `[0, 0, 96, 96]`: the cell 0 of the gear, which is the `gearCell` of the item `sword`), `sourceGrip` `[21, 81]` (the hand on that picture), `uniformScale` 0.49, `frontHandMask` (a circle of radius 4 with a feather of 0.55) and `attachedClips`: `attack`, `armedStand`, `charge`, `combo` |
| The sockets | each frame of those four clips has a socket `{grip: [x, y], rotationDeg, flipX, layer}`: where the hand is in the 160 cell, how the sword is turned, whether it is mirrored, and the layer (all 4,896 are `inFrontOfBody`); the other clips never carry a weapon, and `attack`, `charge` and `combo` are bare-handed when none is worn |
| Not the same everywhere | the clips are the same in every atlas but two of Nam 1 (`qi-refining` `south` and `southeast`: `walk` and `run` have 12 frames, and the image is 1920 wide), so the clips are read for each atlas and never assumed. The sockets differ in all 288, so no two atlases share their clips |

## Design

### 1. The three looks

- `player.looks` is `nam_1`, `nam_2`, `nam_3` (numbers 1 to 3), and `look.<name>.name` is in the text of the world in both languages. The other 17 names and their texts are deleted. No state, event or command changes: `CreateCharacter.look_id` and `major_realm` of `CharacterDetail` are what the client needs.
- Pre-alpha (R15): the data directories of development are made again.

### 2. Where the art is, and how the art file names it

- The folder of a look is `world/configs/character/human/<name>/` with its `manifest.json` (in Git, as the other JSON of the world) and the `atlas/` folders that the manifest names (Git ignores `*.webp`, as for every picture). The old `character/human/body/*`, `character/human/gear` and the 20 portraits are deleted.
- The art file says for a look: `{name, portraits, manifest}`; `bodies` is gone. `tools/worldpush` reads the manifest, and the catalog is made from it.
- `worldpush` checks (an error names what is wrong): the actor has exactly the 6 tiers and the 16 headings, in the order of the facing; every atlas is a file, a WebP; every clip is inside the image (`(column + frames) * cell` wide, `(row + 1) * cell` high); `durationsMs` has one number for each frame; `end` is one of the three; `holdFrame` is a frame of the clip; the clips `walk`, `run`, `attack`, `hurt`, `corpse`, `stand`, `armedStand` and `charge` are there (`combo` too); every clip that `weapon.attachedClips` names is there and has one socket for each frame, with a known `layer` and a number for `rotationDeg`; the picture of the weapon is a cell of the gear sheet; the art file names a portrait for each of the 6 tiers, and each is a file.

### 3. The catalog

- Each atlas is a picture `actor/<name>/<tier>/<heading>` (its own branch `actor/`, which the client never loads with the others) (R7: full names), with the cell and the key by hash, as every picture.
- The catalog gets `actors`, by the number of the look: `{name, portraits, cell, anchor, scale, weapon: {name, sourceGrip, uniformScale, frontHandMask}, tiers: [ [atlas × 16] ]}` where an atlas is its picture id and its `clips`, and the table of clips of an atlas has, each with its sockets (no two of the 288 are alike, so each atlas has its own: measured: 3.1 MB of JSON, 147 KB compressed; if the catalog is too big to read before the login, the clips of a look at a tier move to a file of their own that is loaded with its 16 atlases). `weapon` holds `sourceGrip`, `uniformScale` and `frontHandMask`, and the picture is the `gearCell` of the item as it is today. A tier past the last takes the last.
- `Atlas` of the monsters (16 rows by facing, `fps`) is not touched: a sheet of a different kind. `catalog.ts` holds `ActorArt` and `ClipSet` beside it, and `lookArt` and `BodyCell` are replaced.

### 4. Loading

- 110 MB is too much to load when a player enters, and one atlas is 1280 by 1280 (about 6.5 MB of texture memory, about 0.45 MB to download). So the unit of loading is **one atlas**, loaded when it is first drawn (`WorldArt.actorFrame` asks for it and keeps it while it is asked for), never a branch:
  - while the atlas of a new heading loads, the person stays as it was drawn; its name and its health bar show at once;
  - the login loads, for each of the three looks, the `south` atlas of the tiers 0 and 5 (the body that it shows);
  - an atlas that nothing drew for 60 seconds is freed (`releaseIdleActors`). The texture memory is what the headings in use cost, not 16 for each tier.

### 5. The rig

- `ActorRig` (a Pixi `Sprite`) replaces `CharacterRig`: the texture is the frame `x = (column + i) * cell`, `y = row * cell` of the atlas of the heading, drawn with the foot (80, 114) on the position of the body and at `scale`; the foot never moves when the heading, the tier or the clip changes.
- The heading is the facing of the server as it is (0 to 15): no mirror, no nine views. `directions.ts` stays for the monsters only.
- A clip is played from the time since it began and `durationsMs`: `loop` repeats, `end` says what comes after (`stand`, `armedStand`, or `hold` at `holdFrame`). `walk` and `run` are played by how far the character goes, not by time (see Choices): the frame is from `travel / stride`, each frame weighed by its `durationsMs`, so the feet do not slide at 200 units a second (the clips were drawn for 133 and 180).
- A change of tier or heading keeps the clip and the time it is at.
- The sword is a sprite put at the socket of the frame that is shown, over the body (the layer `inFrontOfBody`, or `behindBody` under the body, where the front hand is not drawn again; a table by layer, R0, so another layer is a new entry): its picture is the `gearCell` of the weapon that the character wears, in `character/human/gear`; it turns on `sourceGrip`, which is put at `grip` of the socket, by `rotationDeg`, mirrored when `flipX`, at `uniformScale` times the scale of the actor. The front hand covers the hilt: the same frame is drawn again over the sword inside the circle of `frontHandMask` round the grip. A frame with no socket, a clip with none, or a character with no weapon of the manifest (`weapon.id` against the name of the item) has no sword.
- The ring at the feet stays (colour of the realm); the growth of the size with the realm is deleted: the tiers differ in the drawing.
- The outline of a highlighted character is a filter on the sprite, as now.

### 6. Which clip: a table by state (R0)

One table `clipsByState` of small entries, in order of priority, each saying when it holds and which clip it plays; a test fails when a state has no entry.

| State (highest first) | Holds when | Clip |
|---|---|---|
| corpse | the character is dead | `corpse`, then holds `holdFrame`; goes back to the table when it lives again |
| struck | a hit landed on it in the last `hurt` clip length, and it is not dead | `hurt`, once |
| charging | it has the activity of a charge (dragon flight), seen by whoever sees the caster | `charge`, holds its last frame until the activity ends |
| attacking | `swing` began in the last `attack` clip length | `attack`, once; each cast of a skill (the normal attack, the release of the dragons) |
| running | the server says the gait is the run and it moves | `run` |
| walking | it moves | `walk` |
| standing | none of the above | `armedStand` when the weapon it wears is the one the manifest names (`weapon.id`, compared to the name of the item), else `stand` |

- The sword is a layer at the sockets (5), only while the character wears it: `attack`, `charge` and `combo` are bare-handed otherwise, and the weapon of the server also chooses `armedStand` or `stand`. The grip table and the swing angle of the old rig are deleted; `gearCell` and the gear sheet stay, for the sword.
- The hit of a normal attack (the number over the target and the spark) is shown `impactMs` after its swing begins, so the picture and the blow meet: the client of the attacker already plays the swing at the press (R8), the server's event is the same instant, and the delay is the client's only.

### 7. The login and the HUD

- Each look is its portrait and its body at the first and the highest tier (the portraits of those tiers and the `south` `stand` frame at the cell size); the choice is among the three.
- The portraits are those of the handover (`avatar-nam/<name>/<tier>.png`, 256 by 256): the art file names them in `portraits`, one for each tier, as pictures `ui/portrait/<name>/<tier>`, and the avatar of the HUD is the one of the tier that the character is at, so it changes with the realm; the login shows the tier 0 and the highest. `chi-dau.png` is not used. Nothing is cut by a tool.

### 8. What is deleted

`render/characterRig.ts`, `pose.ts`, `bodyLayout.ts`, `appearance.ts` (the realm ring stays, in the rig), the tests of the pose and the body; `character/human/body/*` and the 20 `ui/portrait/style-*` from the world and, once `main` no longer asks for them, from the bucket ([art storage](art-storage.md)); `BodyCell` and `LookArt.bodies` in the catalog and in `worldpush`; `player.looks` and `look.*` of the 17 others; the words about them in [looks](looks.md), the docs and the review page, in the same change (R6).

## The poses

All seven clips have a use, but not all can be used as they are drawn:

| Clip | Use | Problem |
|---|---|---|
| `walk`, `run`, `stand`, `armedStand`, `attack`, `hurt` | the table above | none |
| `charge` | the charge of the dragon flight | only that skill has a charge |
| `corpse` | a dead character | nothing makes a person alive again yet, so the return to `stand` after a revival can only be tested by a unit test, and a dead person lies for good |
| `combo` | **nothing uses it** (the owner leaves it so): the normal attack is one swing and a cooldown of 1000 ms, and the channel sample is deleted | a skill that repeats by itself (a channel, a chain of blows) would use it; it stays in the catalog |

The bare-handed limit is gone: the atlases hold no sword, so a character with no weapon attacks and charges with its hands, and the sword is put in the hand of the frame when it is worn. Walking, running and being struck show no sword, as the sockets say.

## The cases

| Case | Result |
|---|---|
| A player chooses Nam 2 | `look_id` 2; the login, the HUD and every client draw Nam 2 |
| A character at the realm 3 | the tier `golden-core`; a realm past 5 takes `spirit-transformation` |
| The realm changes while it walks | the same clip, the same time, the foot unchanged, another tier |
| It stands with the sword worn | `armedStand` with the sword at the socket; without it `stand` |
| It attacks with no weapon | `attack` bare-handed, no sword |
| It attacks with the sword | `attack` with the sword at the socket of each frame, turned by `rotationDeg`, mirrored by `flipX`, the hilt under the front hand |
| It is hit | `hurt` once; the number and the spark `impactMs` after the swing of the attacker |
| It dies | `corpse` falls and holds the last frame; no fade |
| It charges the dragon flight | `charge` for everyone who sees it; on release `attack` |
| A person with another look comes into sight | its name and bar at once; its body when the atlas of its heading is in |
| Nam 1 `qi-refining` turns south | its own 12-frame `walk` of that atlas |

## Order

| # | Step |
|---|---|
| 1 | This plan, approved, and the choices below |
| 2 | `tools/worldpush`: the art file `manifest`, the checks, `actors` of the catalog with the clips and sockets of each atlas; the review page; the three folders in `world/configs/` |
| 3 | The client: the catalog, `WorldArt.actorFrame`, `ActorRig`, the table of clips, the walk by distance; one look in Chrome with the texture memory measured |
| 4 | The loading by look and tier: the waiting screen, the login, a person that comes into sight, the unloading |
| 5 | The states: struck, charge, corpse, the attack and the delay of the hit; the login and the HUD with the portraits of the tiers |
| 6 | Content and clean-up: three looks, the words, the 17 and the old art deleted, [looks](looks.md), the docs, the push to the CDN and `-verify`; the old pictures out of the bucket after the merge |

One pull request, passing `make ci` and `make client-ci`.

## Choices of the owner

| Choice | Options | Proposed |
|---|---|---|
| The feet of `walk` and `run` | by time and `durationsMs`, as the designer says; or by distance and `stride` | by distance (decided): the game goes at 200 (walk) and 240 or 300 (run) units a second, and the clips were drawn for 133 and 180, so by time the feet slide |
| No weapon worn | no sword is drawn, the clips are bare-handed | decided by the designer's new atlases |
| The ring of the realm | stay; or go, since the tier is in the drawing | stay: it is what shows the realm from far |
| The portrait | those of the handover, one for each tier | decided: `avatar-nam/`, and the HUD follows the realm |
| The hurt and the dead of a monster | a monster has its own sheet and no `hurt` or `corpse`; nothing changes | nothing changes |
| `combo` | unused; or the auto-repeat of the normal attack plays it | unused, in the catalog (decided) |

## Risks

- **Texture memory.** One look at one tier is 16 sheets of 1280 by 1280, about 105 MB, and each person on the screen of another look or tier adds the same; a street of people of many looks and tiers would hold hundreds of MB. The cell is 160 and the figure fills about a third of it. If Chrome shows this is too much, the sheets are trimmed (each frame cut to the pixels it has, with its offset, as `frames` of the catalog already say), which `worldpush` can do from the same manifest at a quarter of the memory; it changes no art.
- **The sword at the socket.** The grip, the turn and the mask are the designer's numbers for a picture that the old rig drew another way; they are checked frame by frame in Chrome (the hilt in the hand, the blade turning with the swing, the mirror to the west) and the size of the hand mask may need a change.
- **288 files, 110 MB** in the bucket and in the first visit of a player who changes tier a lot; the hash in the keys and the cache make the second visit free, and only the look and the tier in use are fetched.
- **The catalog grows** by 288 entries with their clips and sockets (about 690 KB, 30 KB compressed): it is read before the login, so it is measured in step 2.
- **Nothing makes a person live again**, so `corpse` is seen and its return is not.
- **The size of the figure.** At 2/3 of a 160 cell the figure is about the old one, but the name and the bar are put at 62 and 60 pixels over the foot as now; they may need to move once it is seen in Chrome.

## Tests

- `worldpush`: a manifest with a missing tier, a missing heading, an atlas that is not a file, a clip outside its image, a `durationsMs` of the wrong length, an unknown `end`, a missing clip or a tier with no portrait is refused with the name of what is wrong; the three manifests of the handover are accepted (288 atlases).
- The catalog: `actors` for each look, the tier past the last, the clips of the atlas of Nam 1 `qi-refining` `south`.
- The client: the frame of a clip at a time (loop, `end`, hold), the frame of `walk` at a distance, the foot the same for every heading, tier and clip, the sword at the socket (position, turn, mirror, mask) and none when it is not worn, the heading index is the facing, every state has an entry in the table and the order of priority, `armedStand` from the name of the weapon, the loading of a look and tier once and its release, a person drawn after its atlases arrive.
- The server: the content has three looks, and a look that is not among them is refused.
- In Chrome: the seven clips of the three looks, in the four main headings and the in-between ones, from `mortal` to `spirit-transformation`: the foot stays, the hair keeps its colour when the clip changes, the sword in the hand of every frame of an attack and a charge and none when it is not worn, the combo chain joins, the corpse holds its last frame, and the character stands again when it lives; the dead of a second tab; the memory of the page.
