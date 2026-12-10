# Stats and skills

Each character has stats of its own (`state.CharacterStats`) and owns the skills that it was given (`state.Skills`; the kinds of skill are in package [`sim/action`](../server/game/sim/action), next to their actions). Both are kept in the `Character` of the zonelayer ([character](entity/character.md)) and travel with it; what a species starts with is in the configuration.

## Stats

Every stat is a whole number, and anything can change it while the character plays (`SetCharacterStats`, [character](entity/character.md)). The speed, the sight, the radius and the visibility are stats too, and the body follows them.

The rules read the final stats (`Character.FinalStats(tick)`): the stats with the modifiers of what the character wears and of what else gives one ([character](entity/character.md#equipment-and-modifiers)). What every event and view tells of the stats is the final ones; the stats themselves change only for good (a level, not built).

| Stat | Meaning |
|---|---|
| `MaxHealth` | how much health the character has at most, and has when it is made; the health that it has now is on its body |
| `MaxEnergy` | how much energy it has at most, and has when it is made, like the health: the energy it has now is on its body. No rule spends it yet |
| `PhysicalAttack`, `MagicAttack` | what its skills scale, by the kind of damage ([damage](#damage)) |
| `PhysicalDefense`, `MagicDefense` | taken away from the damage of the same kind that hits it |
| `CriticalRateBasisPoints`, `CriticalDamageBasisPoints` | how often a hit is critical and how much more it deals; 10,000 is the whole |
| `Accuracy`, `Dodge` | how well it hits and how well it avoids a hit |
| `SpeedPerSecond` | how far it goes in a second, in units; a zonelayer works out how far that is in a tick, rounded to the nearest unit with a half up (`state.RoundedPerTick`) |
| `SightUnits` | how far it sees, in units, at most `MaxSightUnits` ([sight](sight.md)) |
| `Radius` | how far its body reaches from its middle, in units |
| `Visibility` | who is told of its body: `VisibleInSight` or `VisibleToAll` ([sight](sight.md)) |
| `Enlightenment`, `Luck` | no rule reads them yet |

## Progress and who knows what

`state.CharacterProgress` is how far a character has come: `SpiritualQi` and `Experience` (32 bits), `MajorRealm` and `MinorRealm` (the cultivation: a major realm and the minor one in it, each at most 100) and `Level` (at most 100,000,000). It is not a stat: it grows as the character plays (`SetCharacterProgress`): kills and seclusion raise the qi and the experience, and the potential points (`PotentialPoints`, `PotentialSpentPoints`, `PotentialAdded`) are spent on the groups of `potential.groups` ([cultivation](../plan/en/cultivation.md)).

What is known of a character depends on who asks, and each kind of information has its own event (`zonelayer/event`):

| Who knows | What | Event |
|---|---|---|
| everyone who sees its body | the public stats (`state.PublicStats`: the most health, the most energy, the radius, the visibility), the health and the energy | `CharacterEntered`, `CharacterPublicChanged`, `EntityHealthChanged` |
| the other characters of its group in the zonelayer, in sight or not | the shared stats (`Group.SharedStats()`: the public ones, `Group.ShareStats`, and the sight when the group shares its sight) and its progress | `CharacterGroupChanged`, `CharacterGroupLeft` |
| the character itself | all of it, at the start and when its progress changes; then each stat that changes, as it changes (`StatChange`: the stat, what it was and what it is) | `CharacterOwnChanged`, `CharacterStatChanged` |

`ZoneLayerView` holds the same three: the entities with the public stats, `OwnStats` and `OwnProgress` of the viewer, and `GroupMembers`; and the slots of the inventory of the viewer, `OwnInventory` ([item](entity/item.md#inventory)), of its equipment, `OwnEquipment`, its modifiers, `OwnModifiers`, the slots of its skills and of the items that it uses, `OwnSkillSlots` and `OwnUsableItemSlots`, and the milliseconds left of the kinds of item and of the skills that it cannot use yet, `OwnItemCooldowns` and `OwnSkillCooldowns`. Everyone who sees a body is also told the look that its player chose (`LookID`), its major realm (`MajorRealm`), which with the look give its body, and the kind of the weapon that it wears (`WeaponItemID`), the only thing that it wears that is drawn. `SetCharacterStats` and `SetCharacterProgress` tell all three; a change of stats tells the character one `CharacterStatChanged` for each stat that is not the same.

## Skills

Design: [skill activities](../plan/en/skill-activities.md).

- A skill that a character owns is a value (`state.Skill{ID, ReadyAtTick}`, R13): its kind, and the first tick at which it can be used again (0: at once). The package `state` knows only this, `state.Skills` and `state.SkillID`, and imports nothing of skills or actions.
- A character can use a skill only when it owns it: the cast action does nothing for a character that does not.
- What a kind of skill is lives in `action`, one file for each (`skill_normal_attack.go`, `skill_magic_focus.go`, `skill_dragon_flight.go`), each a `skillDefinition` in `skillDefinitionsByID` (`skill_table.go`): its name, its numbers, the action that a cast adds to the zonelayer (none for a passive skill), its range and cooldown as formulas of the caster, and the properties that its description is given. The number of each kind is in `skill_id.go`, never reused:

| ID | Name | Cast | Actions |
|---|---|---|---|
| 1 | `normal_attack` | on a character | [`NormalAttackTrigger`](action/zonelayer.md#zonelayercharacternormalattacktriggeraction) |
| 2 | `magic_focus` | passive | none: its item gives modifiers |
| 3 | `dragon_flight` | at a point, charged | [`DragonFlightTrigger`](action/zonelayer.md#zonelayercharacterdragonflighttriggeraction), [`DragonFlightChargeExpire`](action/zonelayer.md#zonelayercharacterdragonflightchargeexpireaction), [`SkillEntityDragonFlightMove`](action/zonelayer.md#zonelayerskillentitydragonflightmoveaction) |

- A rabbit drops the book of `dragon_flight` every time ([item](entity/item.md)).
- A character owns the skills of its species (`<species>.skills`) and the ones that it learns from an item, each in a slot of its skills ([item](entity/item.md#skills-and-items-that-are-used)); the normal attack is in no slot and is never unlearned.
- Every skill that is cast goes through [`ZoneLayerCharacterSkillCastAction`](action/zonelayer.md#zonelayercharacterskillcastaction) (`CastSkill` of the protocol), on a character or on a point; the skill reads the target it is for (`CastContext{CasterID, TargetCharacterID, TargetPoint, Seq}`). A cast with a number (`Seq`) is told once what became of it, whatever the skill: `CommandResolved` with the skill entity it put in the world, with none, or refused by the kind of an activity, so the client mends what it showed.
- What the skill remembers is in the skill (a cooldown is `ReadyAtTick`), and the action that uses it writes the new skill back (`SetCharacterSkill`). Through an exit the tick is carried as the milliseconds left and comes back in ticks of the zonelayer entered, rounded up ([character](entity/character.md#equipment-and-modifiers)).
- The client is told a skill by its ID alone (`SkillDetail{skill_id}`); it reads the numbers from the public configuration and works out the formulas itself.
- A new kind of skill is a new ID, a new `skillDefinition` in `skillDefinitionsByID`, its actions, its numbers in the world file, its words and its art, and a file in `client/src/skills` with its look ([client](client.md#skills)).

### Numbers

- Every number of a skill is a public value of the configuration, `skills.<skill>.<field>`, the same for every caster (`skillNumber`: a whole number from 0, with no default: 0 when the world file leaves it out). The world file gives them ([world file](world_file.md)); `Welcome` gives them to every client with the other public values.
- The definition lists its numbers (`numbers`); `SkillNumberViews` gives them with their values, which the review page shows (`/skills.json`, [world file](world_file.md)).
- A change of the configuration changes every skill at once: a skill holds no number of its own.

### Formulas

- A number that is worked out from others, and that the client needs too (to draw a range, a ring, a cooldown), is a formula in Go (`action/skill_formula.go`, `skillFormulasByName`) and the same in TypeScript (`client/src/skills`, `SKILL_FORMULAS`). Both run the cases of `server/game/worldfile/testdata/skill_formula_vectors.json` (written by `go test ./server/game/worldfile -run SkillFormula -update`), so they agree (R8).
- Integer division rounds toward 0 in both (`Math.trunc` in the client).

| Formula | Inputs | Value |
|---|---|---|
| `normal_attack.range_units` | `min_range_units`, `weapon_attack_range_units` | their sum |
| `dragon_flight.range_units` | `range_units`, `max_range_units`, `charge_milliseconds`, `charged_milliseconds` | `grownEvenly`: from the first to the second, evenly over the charge, held within both |
| `charge.broken_cooldown_milliseconds` | `cooldown_milliseconds`, `broken_cooldown_percent` | `partOfCooldown`: the percent of the cooldown |

- `grownEvenly(from, to, over, after)`: `to` when `over` is 0 or less, `from` when `after` is 0 or less, `to` when `after` is `over` or more, else `from + (to - from) * after / over`. Example: 400 to 665 over 2,000 ms, after 1,000 ms: 532.

### Activities

- An activity is something a character does that lasts (`state.Activity`, a value, R13): a walk, a charge. The normal attack is instant and starts none.
- The zonelayer state keeps the activities that run, by character, each with a number and the tick it started (`StartCharacterActivity`, `CharacterActivity`, `SetCharacterActivity`, `EndCharacterActivity`, [character](entity/character.md)); an action that is set for a later tick carries the number and does nothing once the activity has ended.
- Each kind (`action/activity_kind_id.go`) declares its tags by hand in `activityKindsByID` (`activity_table.go`), what it settles when it is broken (`whenBroken`), and the percent of the walk speed it keeps (`moveSpeedPercent`, none for 100; the charge keeps `charge_move_speed_percent`):

| ID | Kind | Tags | When broken |
|---|---|---|---|
| 1 | walk | `move`, `broken_by_move`, `broken_by_skill` | |
| 2 | dragon flight charge | `skill`, `dragon_flight`, `busy` | sets `broken_cooldown_percent` of the cooldown |

- What comes asks the tags and decides itself, with the helpers of `activity.go`: a walk calls `beginCharacterMove` (refused by `rooted`, else it breaks `broken_by_move`), a skill or an attack calls `beginCharacterSkill` (refused by `busy`, else it breaks `broken_by_skill`), and a skill that lets the caster walk on calls `beginCharacterSkillKeepingWalk` (the same, but the walk, which has the tag `move`, is not broken: the client declares it with `keepsWalk`). The speed of a step is cut by the least `moveSpeedPercent` of the activities of the character (`activityMoveSpeedPercent`), before the ground adds its own. A refusal is told to the player in `CommandResolved` with the kind that refused, and the client takes back what it showed.
- The clients are told `ActivityStarted` (with the milliseconds it has run, and the milliseconds it has run) and `ActivityEnded` (`finished` or `broken`) by whoever sees the character, and the activities of a character that comes into sight ([protocol](protocol.md)).

### Skill entities

- What a skill puts in the world for a while is a skill entity ([skill entity](entity/skill_entity.md)): the dragons of dragon flight. It has a footprint, so whoever sees a part of it sees it, even without seeing the caster ([sight](sight.md)).
- Each skill sends its own detail: the protocol has a `oneof` of the details of each kind of skill entity ([protocol](protocol.md)). There is no event for what happens once (a blast) and no detail on an activity: build them again, from the design in [skill activities](../plan/en/skill-activities.md), when a skill needs them.

### Normal attack

| Number | Meaning |
|---|---|
| `min_range_units` | the reach with no weapon, from the middle of the caster to the nearest unit of the body of the target (48) |
| `damage_scale_basis_points` | how much of the attack it deals: 10,000 is 100 percent (10,000) |
| `cooldown_milliseconds` | how long after a hit it cannot be used again (1,000); worked out in ticks of the zonelayer at the hit, rounded up |

- The reach is `min_range_units` plus the `item.<name>.attack_range_units` of the weapon worn (the sword: 16), the formula `normal_attack.range_units`. The client is told the reach of a weapon as its content property `attack_range`.
- Out of reach: the attack is told as a miss (`hit` false) and costs no cooldown.
- In reach and ready: told as a hit that begins the cooldown, and a damage is added to the plan.
- In reach and not ready: nothing is told.

### Dragon flight

Dragons thrown at a point after a charge. Pressing the key starts the charge (`DragonFlightChargeActivity`, standing); letting the key go, or a left click, throws the dragons toward the mouse: they start `start_units` from the caster, fly `speed_per_second` until they are the range charged from where the caster stood, go through every character that they pass (the caster aside), and hit each once with magic damage of the scale. The art draws two dragons; they are one skill entity.

| Number | Meaning |
|---|---|
| `range_units` | how far they fly with no charge (400) |
| `max_range_units` | how far they fly after a full charge (665) |
| `charge_milliseconds` | how long it takes to charge fully (2,000) |
| `hold_milliseconds` | how long the key can be held; then the charge is broken (3,000) |
| `charge_move_speed_percent` | the part of its speed that the caster walks at while it charges (50) |
| `broken_cooldown_percent` | the part of the cooldown that a broken charge costs (50) |
| `start_units` | how far from the caster they start (42) |
| `radius_units` | how far from their middle they hit a body (42) |
| `body_units` | how far behind their middle their body trails (208): the footprint, and so who sees them, covers it |
| `speed_per_second` | units a second, worked out in units a tick, rounded with a half up (406) |
| `damage_scale_basis_points` | how much of the magic attack they deal (15,000) |
| `cooldown_milliseconds` | the cooldown, from the throw (3,000) |

- The range grows evenly from `range_units` to `max_range_units` over `charge_milliseconds` (the formula `dragon_flight.range_units`), and stays at the most until the hold ends.
- A hold that runs out breaks the charge: no dragons, and `broken_cooldown_percent` of the cooldown. A skill or an attack is refused while it charges. A walk does not break it: the caster walks at `charge_move_speed_percent` of its speed, a press keeps the walk that goes, a right click while the key is held walks on, and the release keeps the walk too. The dragons leave from where the caster is at the release.
- Only the client of the caster draws the growing ring of the range and the line to the mouse; the others see the charge as an activity of the character.

### The size of the flight animation

- The art of the flight is one sheet of 246 frames at 120 a second (2.05 s), indexed by the seconds flown (`render/flightViews.ts`). Each frame has the position of the dragons in it, so the art agrees with the server only while the speed is the same: it is baked at `speed_per_second` (406) and for the longest range (`max_range_units`, 665). Its source is `clientdraft/src/dragon-flight.js` (`DRAGON_SPEED`, `DRAGON_END_DISTANCE`) and `clientdraft/tools/dragon-illustration.js`.
- A change of `speed_per_second` or of `max_range_units` makes the art wrong (the dragons stop being drawn before the end of the flight, or are drawn past it): bake the sheet again with the new numbers, pack it (`clientdraft/tools/pack_phoenix_atlas.py --skill dragon`), and copy the frames to `art.json`.
- A shorter range (less charge) is drawn as far as it reaches, then the art fades out in 0.3 s (`FADE_SECONDS`), where the baked fade is at the end of the longest range.
- Stretching the sequence in time, or looping its middle frames, does not work: the position is in each frame, so the art would leave the server's dragons.

### Not built yet

What a skill may want that the game does not do yet, and how to build it:

- A skill that hides its caster (or what it puts in the world) from some viewers: sight asks only footprints now. Add a rule to sight that a skill entity or an activity can name (who may see it), read where the footprints are asked ([sight](sight.md)), and keep it a value of the state so a replay agrees.
- A skill steered while it runs (a beam that follows the mouse, a charge whose point moves): a command that changes the running activity or skill entity, told as `ActivityChanged` and `EntityDetailChanged`. The server must limit how often it is taken (a rate in the configuration), and the client must ease between two details instead of jumping.
- A stat that changes a cooldown or a range: the formulas take the caster already (`rangeUnits`, `cooldownMilliseconds` of a definition); add the stat as an input of the formula in Go and in TypeScript, and cases in the vectors.
- Two skills at once (`Alongside`): an activity that a tag lets run beside another; the tags are asked by each action already, so it is a new tag and the helpers that read it.

## Making a skill: what went wrong, and how to avoid it

Read this before a new skill, and add to it each time a bug is found.

### Bugs met

1. **The character kept walking after a cast (off by one tick).** The server steps the walk of tick T before the cast trigger of tick T, and the trigger only then ends the walk. A stand that the client predicts for a cast therefore takes effect from T+1, not T. A rule that predicts a stand sets `afterStep` (`client/src/predict/rule.ts`, `standRule.ts`, `log.ts`: the first tick of the rule is one later, and `resolve` works again from one tick later). A move command itself steps in its own tick. Check the order of the tick before predicting anything. Test: the stand test in `predict.test.ts` fails without it.
2. **A prediction that the truth contradicts must be dropped** (`PredictionLog.drop`), or the character shows what the server did not do. Every new rule says when it is dropped.
3. **The first move is not predicted when the clock of the server is not known yet** (before the first events). A test against the real server must walk once first.
4. **A held key whose charge ended** (the hold ran out, a walk broke it) must be let go, and must show no range again at once. `Intent.update` releases a held skill when its activity is gone; the key up then sends nothing.
5. **An inactive skill must look and act inactive**: while it cools down or an activity refuses it, its slot is dimmed (`skillInactive`, `toggleData(cell, 'dimmed', ...)`), its key aims nothing and the slot on hover shows no range. Without it a second press of a charging skill shows the range again.
6. **Rounding.** Integer division rounds toward 0 in Go and in TypeScript (`Math.trunc`); a speed per tick rounds with a half up. Every formula that both sides use has cases in `skill_formula_vectors.json` (regenerate with `go test ./server/game/worldfile -run SkillFormulaVectors -update`).
7. **A skill entity needs a footprint** that covers all of what is drawn, not only the point it is at, or the client of whoever sees the drawn body loses it while it is still on the screen. The dragons were a square of 84 units around the head, so they went out of the 512 of sight while their body was within it, and the art stopped before the end of the range; the footprint now follows the body (`body_units`, a square for each 64 units). Check that the largest range plus the body fit in the sight, or the footprint's distance from the caster.
8. **Never delete files that are not in git** (the art, the new client files): there is no way back. Move them first.
9. **The numbers are public**: a number the client needs must be in the configuration of the skill and in the list `numbers` of the definition, or the client reads 0.
10. **A skill that is removed leaves much behind**: the number of its ID, its activity kind, the book and the loot, the art entries, the words (en and vi), the sound, the sheet of the review page (`TAG_RULES` in `tools/assetreview`), the test worlds, the proto messages and the generated code in Go and in TypeScript. Search the name in the whole repository.
11. **The refusal** by an activity is told to the player in words (`CommandResolved` with the kind that refused); a new kind of activity needs its words (en and vi).
12. **The cooldown** begins where the design says (at the press, at the end of the charge, at the throw) and a broken charge sets only `broken_cooldown_percent` of it; the client puts back the cooldown that it showed when the server refuses.

### Checks before it is done

- `make ci` and `make client-ci`; after a change of the proto, `make proto-check` and `make client-check`.
- The test against the real server (`npm run integration` in `client/`) for everything that stops, walks or is refused: a unit test with a fake server shares the assumption that may be wrong (bug 1).
- Look at it in the game (`make run-client`, the page with `?debug` gives `window.game`): the caster, a viewer who sees the caster, and a viewer who sees only the skill entity.
- `make refresh-catalog` when the art changed (it writes the local catalog only, not the CDN).

### Designing a new skill: what to ask the owner

Ask all of this before writing code, and write the answers in the design:

1. How is it aimed: at a character, at a point, or not aimed? Does a click out of the range refuse, or hold the point in the range?
2. How is it pressed: the key then a click, the key held and let go, the key again to end it? What does a second press do?
3. Where does the cooldown start: at the press, at the end of the charge, at the end of the effect? What does a broken charge cost (`broken_cooldown_percent`)?
4. Is it an activity? Its tags: `rooted`, `busy`, `broken_by_move`, `broken_by_skill`. What does a walk do to it (break it, or leave it and slow the walk with `moveSpeedPercent`), and what does it do to a skill or an attack pressed meanwhile (refuse, or break)?
5. What refuses it, and what is the text told to the player (en and vi)?
6. The range: a number or a formula (does it grow with a charge or a stat)? The formula must be in Go and TypeScript with vectors.
7. The area: a circle, a line, a band; its numbers; does it hit the caster, allies, the same target twice?
8. What does the caster see and what does a viewer see? Is it seen by whoever sees only a part of it, even without the caster (a skill entity), or only by who sees the caster (an activity)?
9. The art: how many frames, how large, and for which length? Does the art still fit the longest range and the largest area (see [the size of the flight animation](#the-size-of-the-flight-animation))? Is the art in git (R: not yet) and which `ui` IDs?
10. The sound for the cast, the hit and the end.
11. The damage kind and scale; the numbers and their values in each world file (the real world and the two test worlds).
12. How the player gets it: a book (an item), who drops it, how often, its price; and which slot it takes.
13. Is the slot dimmed while it is inactive, and what shows on hover?
14. What the others (monsters) do with it.

## Damage

A hit has a kind (`DamageKind` in `action/damage_kind.go`), which says the attack of the caster that it scales and the defense of the target that is taken away from it, a table (`damageStatsByKind`): `PhysicalDamage` (1: the physical attack and defense; the normal attack) and `MagicDamage` (2: the magic attack and defense; the other skills). A hit of no kind does nothing.

`state.DamageOf(attack, scale, defense)`, with the final attack of the caster and the final defense of the target of the kind:

1. `attack * scale / 10000` in 64 bits, the rest dropped.
2. Less the defense.
3. Never less than 0, and never more than the largest health.

| Attack | Scale | Defense | Damage |
|---|---|---|---|
| 10 | 10000 | 3 | 7 |
| 6 | 8000 | 0 | 4 |
| 10 | 8000 | 3 | 5 |
| 5 | 10000 | 9 | 0 |

A damage of 0 changes nothing and tells nothing.

## Configuration

For each species (`player` for a person, `monster.rabbit` for a rabbit; the file of each is `player_config.go`, `monster_rabbit_config.go`):

| Variable | Meaning |
|---|---|
| `<species>.stats.max_health`, `.max_energy`, `.physical_attack`, `.magic_attack`, `.physical_defense`, `.magic_defense`, `.critical_rate_basis_points`, `.critical_damage_basis_points`, `.accuracy`, `.dodge`, `.walk_speed_per_second`, `.run_speed_bonus_per_second`, `.max_stamina`, `.sight_units`, `.radius`, `.enlightenment`, `.luck` | the stats, each a whole number from 0 to 100,000,000 |
| `<species>.stats.visibility` | `"sight"` or `"all"` |
| `<species>.progress.spiritual_qi`, `.experience` | the progress when it is made, each from 0 to 4,294,967,295 |
| `<species>.progress.major_realm`, `.minor_realm` | from 0 to 100 |
| `<species>.progress.level` | from 0 to 100,000,000 |
| `<species>.skills` | the names of the skills that it owns when it is made (`normal_attack`); a name that is no skill is left out and logged |

For every skill, whoever owns it:

| Variable | Meaning |
|---|---|
| `skills.<skill>.<field>` | a number of the skill (the tables above), public, from 0; 0 when the world file leaves it out |
| `item.<weapon>.attack_range_units` | the reach that the weapon adds to the normal attack, read for a weapon only |
