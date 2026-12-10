# Forms

Status: `agreed` (decided by the owner on 2026-12-06).

A character may change its shape while it stays where it is. A **form** is a whole template of a character (its stats, skills, auto mode, name and picture) that the character takes on when a rule says so. The first user is the pig: a piglet that cannot be hurt and never fights, which turns into a student pig after it has been hit a number of times, and always runs from whoever hits it.

## What there is today

| Where | What |
|---|---|
| `characterDefinitionsBySpecies` (`action/character_config.go`) | one template for each species, from the configuration |
| `state.Species` | what a character is: a person or a kind of monster; it decides the name, the picture, the corpse and the loot |
| `ZoneLayerCharacterDamageAction` | the one place where a hit reaches a character |
| `AutoMode` | patrol, go after a target, hit it, go back; no reaction to being hit ([monster](../../docs/monster.md)) |
| `SetCharacterStats` | sets the stats, makes the body follow and tells who sees it |

## Design

### 1. A form is an axis beside the species

- `state.FormID` (`uint8`) is a number of one species, from 0; a number is never changed or reused. A species with one form (the rabbit, a person) has form 0 only.
- `Character` holds `formID` and `hitsTaken` (the hits since it took its form), in its encoding, its hash and its clone (R13); both travel with it through an exit (R12).
- `CharacterTemplate` holds the `Form` it is made in. A spawner makes form 0.
- `characterDefinitionsBySpecies[species]` holds `forms`, indexed by `FormID`; each `formDefinition` has `templateOf`, `skillNames`, `lootItemNames`, `configPrefix`, its `transitions` and its `hitReaction`.

### 2. Changing the form

- `ChangeCharacterForm(characterID, template)` puts the template on the character: the stats (as `SetCharacterStats` does), the skills and the auto mode, with its home and its round kept; `hitsTaken` is 0 and the focus and the flight are dropped.
- The character keeps its `CharacterID`, body, position, facing, spawner and inventory.
- It tells whoever sees the body with `CharacterPublicChanged`, which holds the `form` (no event of its own).

### 3. Triggers and reactions are tables (R0)

| Table | Keys | Entries today |
|---|---|---|
| `formTriggersByKind` | the kind of a trigger | `hits_taken`: the form is left when `hitsTaken` reaches the number of the configuration |
| `hitReactionsByKind` | the kind of reaction | `none`, `flee` |

- `ZoneLayerCharacterDamageAction` appends `ZoneLayerCharacterHitTakenAction` for every target that lived, whatever the damage, so a hit that does no damage counts.
- `ZoneLayerCharacterHitTakenAction` does nothing for a character that died; else it runs the triggers of the form, and then the reaction of the form it is in.

### 4. Fleeing

- `AutoMode` holds `HitReaction`, `FleeFrom` and `FleeUntilTick`.
- While `FleeUntilTick` has not come, `ZoneLayerCharacterAutoModeRunAction` takes the place, of a few that `RandomNearbyPlace` gives within the activity range of its home, that is farthest from `FleeFrom`, and goes there by the way that it works out.
- A hit puts a modifier on the speed (`<form>.flee.speed_percent`, `<form>.flee.milliseconds`) and sets `FleeUntilTick` again; when it ends the character walks about and goes back as it does today.

### 5. The pig

- Species `pig`, forms `piglet` (0) and `student` (1). Names are `form.piglet.name` and `form.student.name` in the text of the world.
- Both have very high health and defense, no skills, no target (`auto.target_kinds_bitmask` 0, `auto.engage_range` 0) and no attack; the activity range is the whole map and the patrol range scatters them over the village.
- `monster.pig.piglet.transform.hits_taken` says when the piglet becomes the student (the form it leads to is in the table of forms, not in the configuration); the student has no transition.
- A pig that dies is taken out with no corpse and no loot (a species with neither leaves nothing); the spawner fills the place again.

### 6. Pictures

- The rigs of `clientdraft/assets/heo` (`heo-con-mau-05/rig2d` for the piglet, `heo-di-hoc-tao-lai/rig2d/cycles` for the student: a folder for each action with its `manifest.json` and 4 atlases, 16 directions, cells of 384 with the foot at (192, 360)) are made into one atlas for each form by `tools/atlaspack`: 16 rows in the order of the facing of the server (0 is east, clockwise), the clips side by side (`idle` from `stand` 8 frames, `walk` 12, `run` 16, `hurt` 8: 44 columns), the cell cut from 384 to 192 and the foot at 180. The manifests name the directions (`s`, `sse`, ... from the south, to the east, the north and the west), which the tool puts in the order of the server.
- The atlas of the art file says `facings: 16` (a row for each facing, no mirror), `scale`, and for each clip its `column`, `frames` and `fps` (frames over the `durationMs` of the manifest) and `loop: false` for a clip that plays once; the `run` clip says from which speed it plays, and the clip `hurt` plays once, over its time, when a blow lands on the character (before the attack), then the character goes on; the client works that speed out from how far the character was seen to go, since the speed is not a public stat. A clip `attack` is not needed. A form that does not have a clip (the rabbit has no `hurt`) simply never plays it.
- The catalog tells the atlas for each species and form; the rabbit and a person are form 0.

## The cases

| Case | Result |
|---|---|
| A piglet is hit | the hit counts, the piglet runs; at the k-th hit it is a student where it stands, with its new stats |
| A hit does no damage | it counts the same |
| A student is hit | it runs; it has no transition |
| A pig is killed | it is taken out, no corpse, no loot, the spawner makes another |
| A pig meets a person | it goes after no one and uses no skill |
| A piglet is hit while it runs | the flight is made longer |

## Order

| # | Step |
|---|---|
| 1 | This plan |
| 2 | Server: forms, the tables, the hit action, the flight, the pig, the event and the protocol |
| 3 | `tools/atlaspack`, the new atlas of the art file, the checks of `worldpush` |
| 4 | Client: the catalog, the 16 views, the run clip, the rig made again when the form changes |
| 5 | The world file with the spawners of the pigs, the docs, the benchmarks |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- Every species has form 0; every trigger kind and reaction kind has an entry.
- R13 for the new parts of `Character` and `AutoMode`.
- A hit with no damage counts; the k-th hit changes the form, a kill does not; position, `CharacterID` and spawner stay; the stats and skills are the new form's; `hitsTaken` is 0.
- Flight: a pig goes away from the one that hit it, within its activity range, and comes back; it never has a focus.
- The spawner counts a pig that changed form as alive; a dead pig leaves nothing.
- A replay of a fight with a change of form keeps the hash.
- `tools/atlaspack`: the order of the directions against the manifests, the size, the foot, the frames of each clip, the speed and the loop of each clip, and a rig with a direction short of frames refused.
- Client: the row of each facing, the clip by speed, the rig made again.
- In Chrome: hit a pig until it changes, from a second tab too.
