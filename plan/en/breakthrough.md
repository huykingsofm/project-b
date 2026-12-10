# Breakthrough

Status: `agreed` (approved by the owner on 2026-12-10; the rules are the owner's, from 2026-12-10; the numbers are samples that the configuration holds; the points under "To confirm" are not decided).

A player no longer goes up a step of its cultivation as soon as its spiritual qi is enough: it **breaks through**. A breakthrough is a command, with up to 3 pills, that succeeds by a chance. The chance depends on the step, the enlightenment, the qi above what the step asks, and the pills. A failure costs qi, the pills, a wait, and, for a major realm, health. The screen of it is a page of the book, where the character sits in meditation.

## What there is today

| Where | What |
|---|---|
| `cultivationLadder.climb` | takes every step that the qi pays for, at once, after any rise of qi (absorbing, a kill); a person climbs as a monster does |
| `cultivation.person` | `mortal` (one step, `qi_to_go_up` 10,000) then `qi_refining` and the rest; each step has `qi_to_go_up`, `qi_when_killed` and `stats` |
| absorbing | a person absorbs in seclusion by its enlightenment; a kill gives qi by the step of the victim; neither looks at the realm of the one who gets it |
| items | the groups `equipment`, `active skill`, `passive skill`, `usable`, `material` ([items](items.md)); `healing_pill` is a usable item |
| the book | three spreads (equipment and inventory, potential, stats) with a tab for each ([client](../../docs/client.md)) |

## Decided by the owner

1. A **monster** goes on climbing by itself, as it does today. A **player** climbs only by a breakthrough.
2. A **mortal** (major realm 0) cannot have **energy** (`linh lực`, `max_energy`) by any way, and cannot receive or absorb spiritual qi by any way: not by seclusion, not by a kill, not by an item, not by the points of potential, not by equipment. A mortal has no minor steps, and breaks through to the first realm (`qi_refining`) by its enlightenment and **qi refining pills** only: it needs no qi.
3. Every other step needs the qi that its `qi_to_go_up` says. The qi above it is the **surplus**; a surplus raises the chance.
4. The chance of a breakthrough is the sum of: the base of the step; the enlightenment times a number; the surplus (in proportion to `qi_to_go_up`, times a number); and the bonus of each pill. It is held between 0 and a greatest chance. Each of the numbers is in the configuration, for each step where it is not the same for all.
5. A **success** takes `qi_to_go_up` away and the surplus with it (the qi that is left is 0), and reaches the next step as it does today (its stats are added).
6. A **failure** halves the surplus, rounded down, and keeps the rest of the qi (`qi_to_go_up` stays). A failure of a **major realm** takes 30% of the greatest health of the character off its health, and may kill it (it dies as if it were hit). A failure of a minor step takes no health. Success or failure, the pills put in are used up.
7. A breakthrough has a **cooldown**, from 10 minutes to some hours by the step, that starts at the attempt whether it succeeds or not. A character cannot try again until it is over.
8. **Pills.** Each major realm has one pill of its own, with a level equal to the number of its major realm (the qi refining pill is level 1). A breakthrough has a level too: the major realm of the step it reaches (a minor step of the realm A has the level A, as the first step of A). A pill adds, as points of the chance:
   - **the same level:** 10 points, less 1 point for each minor step the breakthrough has gone into the realm (the first step of a realm 0, the second 1, ...);
   - **a level lower by n:** that number divided by 10 to the power n;
   - **a level higher by n:** that number and 10 × n points more.
   A mortal may use only the qi refining pill.
9. At most **3 pills** go in one attempt.
10. The screen is a page of the book, in which the character sits (the clip `meditate`). The left page is the cultivation now, the right page the cultivation after a success. Under them are the places of the pills, the chance, the button and the cooldown, and a **store of breakthrough materials**: it holds only the things that a breakthrough uses (the pills). A success or a failure is told in a line of text.
11. A mortal can use only the skills that cost no energy (it has none).
12. **Death.** A character that is dead can do nothing: it cannot walk, cast, use or pick up an item, change its equipment, enter seclusion or break through. Today a person that dies still walks (a bug that this plan fixes). After `player.respawn_seconds` (the sample: 10) it comes back to life at the **spawn point of the map it died in**, in the same zone, with all its health.

## Design

### 1. How a character climbs (R0)

- A table `climbRulesByKind` of the species: `automatic` (a monster: `climb` as today) and `breakthrough` (a person). The variable is `<species>.cultivation.climbs_by`. A species of the table must have an entry.
- A person's qi rises by absorbing and by a kill as it does, but nothing climbs after it.
- **No qi, no energy for a mortal.** One rule, in one place: a character whose `MajorRealm` is below `cultivation.<species>.qi_from_major_realm` (a person: 1, so a mortal; the monsters: 0) receives no qi (the absorber list leaves it out, the kill reward and every other raise of qi return 0 for it), and its final energy is 0 whatever the base, the equipment, the passives and the points add. The seclusion is refused for it, with a reason that the client shows (the button is dimmed). What the points of `spell` add to the energy is left in `PotentialAdded` (a reset takes it off as it does), but it counts as 0 while the character is a mortal; the points are spent all the same.

### 2. The configuration

- Each step of a ladder gets `breakthrough_base_basis_points` and `breakthrough_cooldown_milliseconds` (the last step has none, and no breakthrough). The step of a mortal has `qi_to_go_up` 0.
- Common variables, `cultivation.person.breakthrough.*`: `enlightenment_basis_points`, `surplus_basis_points` (the chance that a surplus equal to the whole `qi_to_go_up` gives), `greatest_basis_points`, `pill_basis_points` (1,000), `pill_minor_step_loss_basis_points` (100), `pill_higher_level_basis_points` (1,000), `pills_at_most` (3), `failure_health_basis_points` (3,000). Public: the client shows the chance of what is put in.
- The sample numbers: base 70% for a minor step of the first realm, down to 20% for the highest; an enlightenment point +0.2%; a whole surplus +20%; the greatest chance 95%; the cooldown 10 minutes for the first minor step and some hours for the major realms. The owner changes them.

### 3. The pills (R0)

- A new group of the table of items, `breakthrough pill`, with a `level`. The kinds: `qi_refining_pill` (1), `foundation_pill` (2), `golden_core_pill` (3), `nascent_soul_pill` (4), `spirit_transformation_pill` (5), each a stack of the limit of its configuration, the names and descriptions in the text of the world (`vi`, `en`).
- A pill is only used by a breakthrough (the table gives it no use of its own). The rabbit and the deer drop them, for the tests.

### 4. The command

- `Breakthrough{pills}` is a command of the player (`pills` is the `InventoryItemID`s, up to `pills_at_most`; the same stack may be named twice for two pills of it).
- `ZoneLayerCharacterBreakthroughAction` (one action, one engine): it refuses, with a refusal that the player is told, when the character is dead, is at the last step, is in the cooldown, has too little qi, names a stack it does not have or too many of it, or names a pill that a mortal cannot use. Else it works out the chance, takes the pills from the inventory, rolls `context.Rand.IntN(10000)`, and:
  - on success: the qi goes down by `qi_to_go_up` and the surplus with it; the step is reached with its stats (`SetCharacterStats`, as `climb` does); the major realm is told to everyone (`CharacterPublicChanged`);
  - on failure: the surplus is halved; for a major realm the health goes down by `failure_health_basis_points` of the greatest health;
  - both: the cooldown is set, `BreakthroughReadyTick` of the progress; the result is told to the player (`CharacterOwnChanged`, and an event `CharacterBreakthroughResult{success}` for the text).
- `CharacterProgress` gets `BreakthroughReadyTick` (R13: in the encoding, the hash and the clone). The cooldown goes through an exit with the character, as the other times do ([items](items.md)).
- The seclusion ends when a breakthrough begins (it is one more thing a character does).

### 4b. Death and the return

- A person that dies stays where it is as a body with no health (it is not replaced by a corpse); the table of activities and the helpers of every action refuse a dead character (`busy` for the walk, the skill, the item, the pick-up, the equipment, the seclusion, the breakthrough), so no action of it works. The client shows that it is dead and the seconds that are left, and shows no key that would be refused.
- When the person dies, `ZoneLayerCharacterRespawnAction` is set for `player.respawn_seconds` later (the way the regen sets itself). It puts the character at the spawn point of the map of its zone (the same zonelayer), sets its health to the greatest, ends what it was doing, and tells everyone who sees it (`EntityMoved`, `CharacterPublicChanged`, as a spawn does) and the character itself. Its qi, level, items and points are kept.
- A death by a failed breakthrough is a death in this sense: there is no killer, so no reward is given.
- The client takes the state of a dead character from the server, and the prediction of its moves is stopped.

### 5. The client

- `Welcome` tells the numbers of 2 (public) and the tables of the steps; the client works out the chance of what is put in with them (one function, the same cases as the test of the server).
- A fourth spread of the book, a tab `Breakthrough` (the pages `07` and `08`): left, the name of the step, its stats, and the bar of qi with the surplus; right, the next step and the stats that it adds; between them the sitting character; below, three places of pills (a click opens the list of the pills the character holds, with their counts), the chance, the cooldown that counts down, and the button. The button is dimmed while a refusal would follow, and says why.
- Every word is a key of the text of the world. The names of the pills' pictures: `qi_refining_pill` and `foundation_pill` have art in `clientdraft`; the others take a placeholder until art is drawn.

## The cases

| Case | Result |
|---|---|
| A mortal is in seclusion | refused; no qi comes |
| A mortal kills a rabbit | no qi; the experience as before |
| A mortal puts on a robe with `+energy` | its energy is 0 |
| A mortal breaks through with enlightenment and 3 qi refining pills | the chance is the base, the enlightenment and 3 pills; no qi is asked |
| A mortal puts a foundation pill | refused |
| Qi 130% of `qi_to_go_up`, success | the qi is 0 |
| Qi 130%, failure | the qi is 115% |
| A failure of a major realm, health 100 of 100 | health 70 |
| A failure of a minor step | health the same |
| A failure of a major realm at health 20 of 100 | the character dies, and comes back after the seconds at the spawn point with its health full |
| A dead character walks, casts, picks up | refused |
| A mortal casts a skill that costs energy | refused (no energy); a skill that costs none works |
| A pill of the level of the breakthrough, the first step of the realm | +10 points |
| The same pill, the third step of the realm | +8 points |
| A pill 1 level lower | +1 point |
| A pill 2 levels lower | +0.1 point |
| A pill 2 levels higher | +30 points |
| A second attempt in the cooldown | refused, the time left told |
| A monster has the qi it needs | it climbs by itself |

## Order

| # | Step |
|---|---|
| 1 | This plan approved; the sample numbers agreed |
| 1b | Death: a dead character does nothing, and comes back at the spawn point after the seconds |
| 2 | The ladder: the table of how a species climbs, the mortal's rules (no qi, no energy), the new fields of the steps |
| 3 | The pills, and the command with its action, the chance, the cooldown and the result |
| 4 | The page of the book and the texts |
| 5 | The world file, the docs, the tests |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- The chance for every case of the pills (same level, minor steps, lower, higher), the enlightenment, the surplus, the greatest chance.
- A success and a failure with a fixed generator (the same numbers give the same result on a replay); the qi after each; the health after a major and a minor failure.
- The refusals: a mortal with a pill of another level, a cooldown, too little qi, a stack not owned, too many pills, a dead character, the last step.
- A mortal: no seclusion, no qi from a kill, no energy from equipment and from points.
- A monster climbs by itself.
- R13 for `BreakthroughReadyTick` and for the return tick of a dead character; a character that takes an exit keeps its cooldown.
- Death: a dead character refuses every command; it comes back at the spawn point after the seconds; the same hash on a replay; a death by a breakthrough gives no reward.
- The client: the chance shown for the places of the pills, the button dimmed with its reason, the page for each step.
- In Chrome: break through as a mortal with pills, fail and succeed, see the cooldown, the sitting character and the line of text.

## To confirm with the owner

- **Return of a dead character:** the seconds are `player.respawn_seconds` (sample 10); the health is full; the qi, the level and the items are kept. Right?
- **The store of breakthrough materials:** a view of the inventory that shows only the breakthrough pills (no second container; the pills stay in the slots of the inventory until the breakthrough takes them), from which the player puts up to 3 in the places of the page. Or a separate container that holds only those materials, with its own slots and its own transfers?
- Only the qi refining and foundation pills have art now; the other three take a placeholder.
