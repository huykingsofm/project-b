# Gait, stamina and the unit of the points

Status: `built` (the owner approved the numbers and the names on 2026-12-06). Deviations from the first proposal: the regen action keeps the `Every` of the zone (`regenEveryMs`) as its period of run, and the stamina regen of a tick is `ceil(units * span / period)` as the health is; `CharacterStats` has `MaxStamina` (public, in `PublicStats`), and `Stamina` and `Gait` are fields of `Character` (not of the body), told by `GaitChanged` and `StaminaChanged` events and by `CharacterDetail`; the run rules (`runRulesByKind`) are `never`, `chasing` and `threatened`; a character with `max_stamina` 0 (a monster) pays nothing; a character that holds Shift while it stands does not get its stamina back until it lets go; a player in auto mode walks.

A character goes in one of two **gaits**: it walks, or it runs and goes faster. A person runs while the player holds Shift, and pays for it with **stamina**, a new bar. A pig and a rabbit run by what they do (a pig that is near a person or was hit, a rabbit that goes after a person). The server tells the gait, so the client draws the clip that fits. Health, energy and stamina are counted in a finer unit, so that a part of a point can be paid and healed.

## What there is today

| Where | What |
|---|---|
| `CharacterStats.SpeedPerSecond` | one speed for a character; a modifier may change it (the flight of a pig is +60 percent) |
| `ZoneLayerCharacterRegenAction` | every `regenEveryMs` of the zone, 1 health to every living entity |
| `ZoneLayerCharacterDamageAction`, `DamageOf` | health taken = attack by the scale, less the defense, in whole points |
| `AutoMode.HitReaction`, `FleeFrom`, `FleeUntilTick` | the pig runs to the one of 6 places that is farthest from the attacker; `<form>.auto.flee_milliseconds` (how long it flees after a hit) and `.flee_speed_percent` (its speed modifier) |
| client `pointer.ts`, `characterViews.selfRunning` | Shift is read and the player's own character is drawn running; the server does not know |
| `hud.css` `.hud-skills` | one frame holds the slots and the bars, so the two diamonds are at the middle of both |

## Decided by the owner

1. Health, energy and stamina are counted in units of 1/100 of a point (a whole point is 100). The attacks and the defenses are counted in the same unit, so a hit takes the same share of health as today. The client divides by 100 and rounds up to show them.
2. Health heals 100 units every 5 seconds (one old point every 5 seconds); the amount of a tick is worked out from the tick of the zone and rounded up.
3. Stamina starts at 100 points (10,000 units), is public, heals 1,000 units every 5 seconds (worked out for the tick, rounded up) while the character does not run, and costs 10 units a tick of running. A character that runs with no stamina walks. It needs at least 1,000 units to start to run; one that runs below 1,000 runs on until it has none.
4. Every character has a walk speed and a run speed; the run is the walk plus a bonus: a person +40, a rabbit +20 (while it goes after someone), a pig +100. The walk speed of a pig is the speed of a person.
5. A pig walks while it was not hit and no person is within 100 units; else it runs. A character that runs away goes first away from the one that hit it; when the way that way is too short it goes the other way.
6. The HUD has the stamina bar, yellow, under the energy bar; "mana" is named "linh lực" (`ui.energy`); the frame of the slots (skills, equipment) is apart from the frame of the three bars, and the diamonds are at the middle of the two rows of the slots. `player.stats.max_energy` stays 0 for now.

## Design (proposals)

### 1. The unit

- `state.PointUnits = 100` (a whole point). `MaxHealth`, `MaxEnergy`, the new `MaxStamina`, the attacks, the defenses and everything that adds or takes health, energy or stamina are in units: the configuration, the items (`healing_pill`), the skills.
- The protocol tells units; `client/src` divides in one place (`ui/points.ts`: `wholePoints(units) = ceil(units / 100)`), for the bars, the tooltips, the stat panel and the numbers over a hit. The client works out the damage of its own skills in units too.
- Pre-alpha: nothing is kept (R15); the data directories of development are made again.

### 2. Stamina and the heal

- `Stamina` and `MaxStamina` in `Character` (encoding, hash, clone: R13); `max_stamina` in `<species>.stats.*`; the heal of a zonelayer becomes the variables `zonelayer.regen.health_units`, `.stamina_units` and `.period_milliseconds`, in place of `regenEveryMs` of the zones (R7).
- `ZoneLayerCharacterRegenAction` runs every tick and gives each living character `ceil(units * tickMs / period)` of health, and of stamina when it is not in the run gait.
- Running costs 10 units in each tick that the character moves in the run gait (in `ZoneLayerCharacterMoveToAction`, where the step is taken). With less than 10 units left it goes back to the walk gait.
- The stamina is told to everyone who sees the body (it is public) as `CharacterStaminaChanged`, made only when the whole points that the client shows change (a tick in ten while it runs), not in every tick.

### 3. Gait

- `state.Gait` (`GaitWalk`, `GaitRun`) in `Character`. `CharacterStats` has `WalkSpeedPerSecond` (the old `SpeedPerSecond`, renamed) and `RunSpeedBonusPerSecond`; the speed of the character is the walk speed, plus the bonus in the run gait, then its modifiers. The configuration: `<species>.stats.walk_speed_per_second` and `.run_speed_bonus_per_second`, for each form.
- `CharacterPublicChanged` and `CharacterDetail` say the `gait`, so a client never works it out from how far a body went (the client estimate of the speed and `fromSpeedPerSecond` of the art file are taken out). A sheet with a `run` clip plays it in the run gait; one with none plays `walk`.
- Who sets the gait: a table by kind (R0), `gaitRulesByKind`, of the auto mode of a form, `<form>.auto.run_when`: `never`, `chasing` (it has a focus: the rabbit) and `threatened` (it is within `auto.threat_range` of a person, or was hit in the last `auto.alarm_milliseconds`: the pig). The auto mode takes it each reaction.

### 4. Running away

- The pig no longer has a speed modifier (`flee_speed_percent` is taken out; the gait gives the speed). `flee_milliseconds` becomes `auto.alarm_milliseconds`: how long after a hit the pig stays alarmed.
- Where it goes: from where the threat is (the one that hit it, or the nearest person in range) it goes along the line away, as far as it can within the activity range of its home. When the way on that line is shorter than `auto.flee_min_distance` it goes the opposite way.

### 5. The command of the player

- `SetRun` (`bool run`), a command of the player: Shift pressed is `true`, let go (or the window loses the focus) is `false`. It is a command of its own, and not a flag of `MoveTo`, because Shift changes while the character stands or while it follows a path, a move replaces the order of the character, and the server also ends the run by itself (no stamina). It translates to `ZoneLayerCharacterRunSetAction`, which sets the gait if the player may run (stamina rule) and does nothing for a character in auto mode of a monster.
- The prediction of the own character uses the gait that the server told and the speeds of its own stats (`OwnChanged`), so the walk of the client and the server agree.

### 6. The HUD

- Three bars (health, energy named `linh lực`, stamina) in their own frame; the slots in theirs, with the diamonds at the middle of the two rows. A new key `ui.stamina`, `Thể lực` and `Stamina`.

## The cases

| Case | Result |
|---|---|
| Shift held, 1,000 units or more | the character runs, 10 units a tick, +40 speed |
| Shift held, less than 1,000, not running | it walks |
| Running with 700 units | it runs on until 0, then walks; Shift still held does not make it run again until 1,000 |
| A person comes within 100 of a pig | the pig runs from that person; it walks again when none is within 100 and the alarm after a hit has ended |
| A pig is hit | it runs away from the one that hit it for `alarm_milliseconds` |
| The way away is a wall | it goes the other way |
| A rabbit goes after a person | it runs, +20 |
| A sheet has no `run` clip | the client plays `walk` in the run gait |

## Order

| # | Step |
|---|---|
| 1 | This plan, approved |
| 2 | The unit: every number of the configuration, the formulas, the heal, the client divide |
| 3 | Gait and speeds: the stats, the table of rules, the auto mode, the pig and the rabbit |
| 4 | Stamina, `SetRun`, the events and the protocol |
| 5 | Client: Shift sent, the gait drawn, the bars, the frames of the HUD |
| 6 | The world file, the docs, the benchmarks |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- R13 for `Stamina`, `Gait` and the new stats; every kind of `gaitRulesByKind` has an entry.
- The heal of a tick rounds up and adds to the rate of the configuration over a period.
- The start of the run needs 1,000 units; a run in progress goes on below it and ends at 0; the cost is 10 a tick of a move, none when it stands.
- A pig: walks with no person within 100; runs from a person within 100; runs from the one that hit it; the opposite way when the first is short; the same hash on a replay.
- A rabbit runs while it has a focus.
- The client: `wholePoints`, the clip by gait, Shift sends `SetRun`.
- In Chrome: Shift with a person, the yellow bar going down and up, a pig that runs when I come near, the diamonds between the rows.
