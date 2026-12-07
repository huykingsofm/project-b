# Cultivation, spiritual qi, experience and level

Status: `pending approval` (decided by the owner on 2026-12-07 in questions and answers; the numbers of the samples are not decided).

Every character has a **cultivation**: a ladder of realms, major and minor, that it climbs by absorbing **spiritual qi**, which each zone makes and holds in a pool. Every kind of character (a person, a rabbit, a pig) has a ladder of its own, with its own names, steps and amounts of qi. A character that kills another is given qi and experience; experience makes a **level**; a level gives **potential points** that a player spends on its stats. A player absorbs only while it is in **seclusion**; a monster absorbs all the time.

## What there is today

| Where | What |
|---|---|
| `state.CharacterProgress` | `SpiritualQi`, `MajorRealm`, `MinorRealm`, `Experience`, `Level`; set from `<species>.progress.*` when a character is made; nothing raises them |
| `state.CharacterStats` | the stats, with `Enlightenment` (ngộ tính), `MaxEnergy` (shown as `linh lực`), `MaxStamina`, `SightUnits`; counted in the units of the points where `PointStats` says so |
| `SetCharacterStats` | sets the base stats of a character, makes the body follow and tells whoever sees it |
| `ZoneLayerCharacterDamageAction` | the one place where a hit kills; it knows the caster and the target when the target dies |
| activities (`state/activity.go`, [skill activities](skill-activities.md)) | what a character does that lasts, with tags that each kind declares and helpers that refuse or end the others |
| forms ([forms](forms.md)) | a form is a whole template: stats, skills, auto mode; the progress of a form is not part of it |
| `zones[]` of the world file | the map, `layers`, `capacity`, the tick of a zone |
| `ui/hudLabels.ts` | the six names of the major realms, `Phàm Nhân` to `Hóa Thần` |

## Decided by the owner

1. A zone has **one pool of spiritual qi**, shared by all its zonelayers: it makes `rate` qi each second and holds at most `capacity`.
2. A zonelayer reports its demand to the zone, the zone shares the pool by proportion, and each zonelayer shares what it is given among its absorbers by their enlightenment.
3. Qi is counted in hundredths (as the points are): 1 enlightenment absorbs 100 units a second.
4. A person absorbs only in seclusion; a monster always. Any other thing that a person does ends the seclusion.
5. A kind of character has its own ladder: names, the number of major realms and of minor steps, the qi to go up, the qi that whoever kills it is given, and the stats it adds.
6. Going up a step takes the qi of the step away and keeps the rest; at the last step the qi goes on adding up.
7. Going up a step adds its stats to the base stats once. The first step of a major realm adds only the stats of the major realm, and the other steps add only their own. The first step of a ladder is the ordinary one: it adds nothing and gives no qi when its holder is killed (the number is 0 in the table, no rule).
8. A killer is given qi (by the step of the victim) and experience (a fixed number of the species of the victim); only the one whose hit killed. A person killed gives the same as a monster.
9. A monster has a fixed level from the configuration and gains no experience. Each kind of character that gains experience has its own table of levels.
10. A level gives 5 points (a number of the configuration). A player spends them on four groups, each stat of a group rising by its own number for each point, added to the base stats at once: `lực` (health, physical attack, physical defense, stamina), `pháp` (magic attack, magic defense, energy, enlightenment), `hoạt` (sight, walk speed), `bạo` (critical rate, critical damage). The list of the groups is in the configuration and may change at any time.
11. Points can be taken back: what was added to each stat is kept, and a reset takes exactly that off and gives the points back.
12. The ladders and the tables of levels are variables of the configuration (JSON values), public where a client shows them.
13. A form sets the step and the stats of the character from its template, as it sets the stats today.
14. Server and HUD are one pull request. The seclusion of a player that is away (offline) is left for later.

## Design

### 1. A ladder

- `CultivationLadder` is a value of the configuration, `cultivation.<species>` (`cultivation.person`, `cultivation.rabbit`, `cultivation.pig`): a list of major realms; each has `name` (a key of the text of the world), `entryStats` (the stats it adds when a character comes to its first step) and a list of minor steps; each step has `name`, `qiToGoUp` (units; none for the last step), `qiWhenKilled` (units) and `stats` (the stats it adds; the first step of a major realm has none, since `entryStats` is its own).
- A stat of `stats` is a stat of `CharacterStats` by the name of its variable (`max_health`, `physical_attack`, ...), in the unit of the configuration, so a point stat is in hundredths like `<species>.stats.*`.
- A step is the pair `MajorRealm`, `MinorRealm` of `CharacterProgress`, which stay as they are. A species without a ladder has none of this: it never goes up and gives no qi.
- The `qiWhenKilled` of the first step is 0 by the table, as any other number.

### 2. The pool of the zone

- `zone.State` holds `spiritualQi` (units), set to 0 when the zone is made; `zones[]` of the world file says for each zone `spiritualQi: {perSecond, capacity}`, so a zone with none makes none.
- `ZoneSpiritualQiMakeAction` runs every `zone.spiritual_qi.period_milliseconds` and adds `perSecond * period / 1000` up to `capacity`; it sets itself again, as the regen does.
- The pool is owned by the zone (R12): a zonelayer neither reads nor changes it, it sends a message.

### 3. Absorbing

- Who absorbs is chosen by a table (R0), `absorptionRulesByKind`, of the species: `always` (a monster), `in_seclusion` (a person), `never`; the variable is `<species>.cultivation.absorbs_when`.
- Every `zone.spiritual_qi.report_period_milliseconds` a zonelayer works out the sum of the enlightenment of its absorbers and sends the zone `ZoneLayerSpiritualQiDemandMessage{layer, enlightenment, periodMilliseconds}`; a lost message is dropped (`OnFail`), and the next period says it again.
- The zone works out the demand of each layer, `enlightenment * period` in units, and the total. When the pool holds the total, each layer is given its demand; else each is given `pool * demand / total`, rounded down, in a fixed order of the layers; the pool is lowered by what was given. It sends each layer `ZoneSpiritualQiGrantMessage{amount}`.
- The zonelayer shares the grant among the characters that absorb **when it arrives**, each by `amount * enlightenment / sum`, rounded down, and the rest goes to the first in the order of the state; a grant that finds no absorber is dropped, and the pool refills at its rate. A character's qi rises by its share (`ZoneLayerCharacterSpiritualQiAbsorbAction`), up to the largest number the field holds.
- The grants come once in a period, so the qi of a character rises in steps; the client shows the bar as it is told.

### 4. Going up a step

- After the qi rises (by absorbing or by a kill) the action checks `qiToGoUp` of the step; while the qi holds it and the step is not the last, the step is taken away and the next one is reached, so one gain may go up several steps.
- Reaching a step adds its stats (or `entryStats`, for the first step of a major realm) to the base stats with `SetCharacterStats`.
- The major realm of a character is told to everyone who sees it (`CharacterPublicChanged`), since the picture follows it ([human sprites](human-sprites.md)); the qi, the step, the experience, the level and the points are told to the character itself (`CharacterOwnChanged`).

### 5. A kill

- `ZoneLayerCharacterDamageAction`, when the target dies, appends `ZoneLayerCharacterKillRewardGrantAction{killer, victim}`, for a person and for a monster.
- It gives the killer the `qiWhenKilled` of the step of the victim by the ladder of the victim's species, and the experience of the species of the victim (`<species>.cultivation.experience_when_killed`, in whole numbers). A killer that has no experience table takes no experience.
- Qi goes up the killer's steps as in 4.

### 6. Experience and level

- `levels.<species>` (JSON): `experienceToGoUp` for each level, `pointsPerLevel` (5), and the greatest level. A species without it has no experience.
- Experience goes up the levels as qi goes up the steps (the cost taken away, the rest kept, several levels at once), and a level adds `pointsPerLevel` to `CharacterProgress.PotentialPoints`.
- `CharacterProgress` gets `PotentialPoints` (the points not spent), `PotentialSpentPoints` and `PotentialAdded` (the sum added to each stat by the points; a value of the shape of `CharacterStats`), in the encoding, the hash and the clone (R13).

### 7. Potential points

- `potential.groups` (JSON, public): a list of groups, each with `name` (a key of the text) and the stats with their `perPoint`; a point stat is given in whole points (1,000 units = 10 points), the rate in basis points.
- `SpendPotential{group, points}` is a command of the player; `ZoneLayerCharacterPotentialSpendAction` refuses (a refusal told to the player) when the group is not in the list, the points are more than the character has, or a stat of the group would pass its largest (the sight, 8,192). Else it adds `perPoint * points` to the base stats, adds the same to `PotentialAdded`, and moves the points to `PotentialSpentPoints`.
- `ResetPotential` is a command of the player; its action takes `PotentialAdded` off the base stats, gives `PotentialSpentPoints` back to `PotentialPoints`, and empties both.
- The list of the groups may change in a running game (`Store.Apply`): a reset takes off what was added, whatever the list says now.

### 8. Seclusion

- `ActivityKindSeclusion` is a kind of the table of activities, with the tags `seclusion`, `broken_by_move`, `broken_by_skill` and a new tag `broken_by_other_action`; the helpers of the other actions (a use of an item, a pick-up, a change of equipment, a hit taken) end it when they begin, as `beginCharacterMove` and `beginCharacterSkill` do. The seclusion of a character that dies or leaves ends with the activities (`broken`).
- `SetSeclusion{on}` is a command of the player, like `SetRun`: `ZoneLayerCharacterSeclusionSetAction` starts the activity (refused when another activity is `busy`) or ends it.
- A character in seclusion is one that `absorbs_when: in_seclusion` counts; the seclusion of a character that is hidden (away) ends.
- The character plays the clip `stand` while in seclusion; the HUD says that it is in it.

### 9. The client

- `Welcome` tells the ladder of the person, the table of levels and the groups (public variables); `CharacterOwnChanged` tells the qi, the step, the experience, the level and the points.
- HUD: a bar of qi toward the next step with the name of the step, the level with a bar of experience, the potential points with a panel of the four groups (each stat with its rate, buttons that spend 1 point and all, a reset), and a button and a key for the seclusion. Every word is a key of the text of the world, in `vi` and `en` ([i18n](i18n.md)).
- The names of the realms in `hudLabels.ts` move to the text of the world (`realm.person.<major>.name`).
- The qi is shown in whole points (`wholePoints`), as the others are.

## The cases

| Case | Result |
|---|---|
| A pool holds 100; three layers ask 25, 25, 50 | each is given what it asked |
| The pool holds 100; three layers ask 100, 100, 200 | 25, 25, 50 |
| A layer is given 100; absorbers with enlightenment 50 and 150 | 25 and 75 |
| A grant finds nobody absorbing | dropped |
| A person walks while in seclusion | the seclusion ends, the walk goes on |
| A rabbit kills a person | the rabbit is given the qi of the person's step; it has no experience table, so no experience |
| A killer is at the last step | its qi goes on adding up |
| A step needs 1,000 and the qi is 1,300 | the step goes up and 300 is left |
| 5 points to `lực` with `max_health` at 10 points a point | the health rises by 50 points; the same is in `PotentialAdded` |
| Points are reset after a group was changed | the stats lose exactly what was added |
| Points are spent on `hoạt` while the sight is at 8,192 | the spending is refused and no point is taken |
| A piglet becomes a student pig | its step and stats are the template's |

## Order

| # | Step |
|---|---|
| 1 | This plan, approved; the sample numbers agreed |
| 2 | The ladders and the tables of levels in the configuration; going up steps and levels; the kill reward |
| 3 | The pool of the zone, the demand and the grant, absorbing; the ladder of the rabbit and the pig |
| 4 | The seclusion, the points and the reset: commands, actions, events and the protocol |
| 5 | The client: the HUD, the texts, the panel of points |
| 6 | The world file, the docs, the benchmarks |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- R13 for the new fields of `CharacterProgress`; every kind of `absorptionRulesByKind` has an entry.
- A ladder with a step that adds stats, with the first step of a major realm; several steps with one gain; the last step; the rest of the qi kept.
- The share of the pool for each case above, and the same hash on a replay.
- A kill by a person and by a monster, of a person and of a monster; a killer with no table of levels.
- Spending, refusing, resetting after the list of the groups changed; the point stats in hundredths.
- Seclusion: starts, ends by a walk, a skill, an item, a pick-up and a hit; a person absorbs only while in it; a monster always.
- The client: the HUD for each case, the panel of the groups, the key of the seclusion.
- In Chrome: kill a rabbit and see the qi and the level rise; spend points and reset; enter seclusion in a zone with qi and step up; a second tab sees the realm change.

## To confirm with the owner

- Which acts besides a walk and a skill end the seclusion (the list in 8 is a proposal).
- A monster that kills is given qi (here it is, by the same table).
- A grant that finds no absorber is dropped (it could be sent back to the pool).
- The seclusion plays the `stand` clip until art is drawn for it.
- Experience that is left after a level is kept, as the qi is.
