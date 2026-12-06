# Skill activities

Status: `agreed` (decided by the owner on 2026-12-06: the tag model, then the shapes, the numbers and the formulas of the skills the same day).

A skill may take time: it charges for a while before it is cast, or it hits again and again while its caster stands still; and what it makes may lie in the world (a ring of fire, a band, a dragon), of any shape, which may change from one cast to the next. There is no rule shared by all the skills: each skill decides what it refuses, what breaks it, when its cooldown starts, what it keeps while it runs, what it puts in the world, who is told of it and how it is drawn. This plan gives a character **activities**, numbered, each of a kind that declares its **tags**; gives every entity a **footprint** that says who sees it; gives the skills **one set of numbers** in the configuration that the client is told, with **formulas** that the client and the server both run; and builds samples on them.

## What there was

| Where | What |
|---|---|
| `zonelayer.State.GiveOrder` | numbered a new order of a character; the order before was replaced |
| `ZoneLayerCharacterMoveToAction` | took a number on its first run, and stopped when the number of the character was no longer its own |
| `ZoneLayerCharacterSkillCastAction` | checked the caster, the skill and the cooldown, gave an order (which stopped a walk), then appended the action of the skill |
| `ZoneLayerCharacterCommandResolveAction` | told the player that a move with its `seq` took effect |
| `CommandResolved` | told the player that a command took effect, and the entities it made; a command refused by the game was told nothing |
| `Plan.Cancel` | cancels only what is planned for the tick that runs; an action scheduled for a later tick cannot be cancelled |
| the numbers of a skill | read once from `<species>.skill.<name>.<field>` when the skill was made (a character made, an item learned) and kept in the skill; a rabbit and a person had other numbers for the same skill |
| `SkillDetail` | the range, the cooldown, the area and the numbers of a projectile, worked out by the server and told with each skill |
| `ProjectileEntity` | the dragons of the dragon flight, an entity of a kind of its own |
| sight | an entity is seen when its position is within the sight of a character; its size does not count ([sight](../../docs/sight.md)) |
| client `game/skills.ts` | `CAST_OF_SKILL`, a table of how each kind of skill is aimed and whether it repeats |
| client `Casting.cast` | stopped the walk, started the cooldown, turned the character and swung, at once |
| client `Esc` | gave up the aim and the walk |

## Design

### 1. An activity

- An activity is something a character does that lasts: a walk, the charge of a skill, a channel. It says what the **caster** does; what a skill puts in the world is an entity (5), and what happens once is an effect (6).
- `state/activity.go`:
  - `ActivityKindID`, a number of the register (`action/activity_kind_id.go`), counted from 1 and never changed (R11).
  - `Activity` interface: `Kind()`, `EndTick()` (0 for none), `Clone()`, `Encode`, `Hash`. A kind holds what it needs while it runs (a charge holds its point and its ticks; a channel holds its line and the pulses left).
  - `ActivityDecoder`, given to the decode of a state, like `SkillDecoder`.
- The zonelayer state holds the activities that run, by character, each with its number (`RunningActivity`); the counter `lastActivityNumber` is on the character and travels with it, so a number is never used twice. `orderNumber` and `GiveOrder` are deleted.
- State methods (R5, R9):

| Method | What it does |
|---|---|
| `StartCharacterActivity(characterID, activity) uint64` | numbers the activity, adds it, turns the body toward its point, writes `ActivityStarted`, returns the number |
| `CharacterActivity(characterID, number) (Activity, bool)` | the activity that runs with the number, false when it ended |
| `CharacterActivities(characterID)` | a copy of every activity that runs |
| `SetCharacterActivity(characterID, number, activity)` | keeps the new data of an activity that runs (a channel with one pulse less) |
| `EndCharacterActivity(characterID, number, reason)` | takes it out and writes `ActivityEnded` (`finished` or `broken`) |

- A character that dies ends every activity it does (`broken`), and one that leaves the zonelayer takes none with it.
- A scheduled action carries the number of its activity and does nothing when `CharacterActivity` says false. This is how a walk, a charge or a pulse stops: nothing is cancelled in the platform.
- The data of a running activity may change (`SetCharacterActivity`); nothing that is shared assumes that what a client was told of it at the start stays.

### 2. Tags

- Each kind of activity declares its tags by hand, in the table `activityKindsByID` (`action/activity_table.go`, R0), as a bitset (`ActivityTags`). Tags are never in the state.

| Tag | Meaning |
|---|---|
| `move` | it is a walk |
| `skill` | it is a skill |
| `rooted` | a walk that comes is refused |
| `busy` | a skill or an attack that comes is refused |
| `broken_by_move` | a walk that comes ends it |
| `broken_by_skill` | a skill or an attack that comes ends it |
| one tag of each skill (`charged_blast`, …) | the skill that it is of |

- There is no list of rules and no order of asking. What comes asks only which tags the activities of the character have, and decides itself, with the helpers of `action/activity.go`, a library and not a framework:
  - `beginCharacterMove`: a walk is refused when an activity is `rooted`, the kind is returned; else every `broken_by_move` activity ends.
  - `beginCharacterSkill`: a skill or an attack is refused when an activity is `busy`; else every `broken_by_skill` activity ends.
  - `breakCharacterActivitiesTagged` ends them as `broken`, and calls the `whenBroken` of the kind (a charge sets a part of its cooldown).
  - `characterActivityTagged` finds the first activity with a tag: a skill looks for its own tag to release a charge.
- An activity running beside another (`Alongside`) is not needed by these skills: it is left as a comment until a skill needs it.

Demo, with a channel running (`skill, channel_beam, rooted, broken_by_skill`):

1. The player clicks to walk: the walk finds `rooted` and is refused; the character stays and keeps channelling, and the client is told the kind that refused.
2. The player casts another skill: nothing is `busy`, so the channel, `broken_by_skill`, ends as broken, and the skill is cast.

### 3. The numbers of a skill

- Every number of a skill is a variable of the configuration `skills.<name>.<field>` (`skills.dragon_flight.range_units`), declared by the skill with its default and `config.Public`, so `Welcome` tells it to every client. A skill has one set of numbers, whoever owns it: the numbers of a person are kept, and the rabbit takes them.
- A skill holds no number: it reads the snapshot of the configuration of the tick when it needs one. What a character holds of a skill is only what is its own (the tick it is ready again).
- Who owns a skill stays a list of each owner: `player.skills`, `monster.<species>.skills`, and the slots that an item fills.
- `<species>.skill.<name>.*` is deleted, and so is the reading of the numbers in `NewSkill`.

### 4. The formulas of a skill

- What a skill works out from its numbers and from its caster (its range, its radius, its cooldown, a range that grows while it charges) is a **formula**, a function of the skill, in Go for the server and in TypeScript in the file of the skill for the client. The constants are numbers of the configuration (3), never in the formula.
- The server decides with it; the client runs it to draw and to predict at once ([R8](../rule/r08-player-first.md)): the circle of the range, the area at the mouse, the cooldown at a press.
- **One table of cases for both** (`server/game/worldfile/testdata/skill_formula_vectors.json` beside the vectors of the walk): the Go test writes the inputs and what each formula gives, and the client test runs its formulas on the same inputs and finds the same. A formula changed on one side and not on the other fails `make ci` or `make client-ci`.
- A formula reads only what the client of the player has of itself (its stats, its equipment, its activities, the numbers of `Welcome`). What another player must see exactly is not worked out by its client: the server puts it in what it tells (5, 6), and each skill and each action decides what that is.
- `SkillDetail` keeps only `skill_id`: the range, the cooldown, the area and the numbers of a projectile are worked out by the client.
- The cooldown is a formula too: every skill has `cooldownMilliseconds(caster)`, which today gives its number of the configuration; a stat that changes it later is added in the formula, with no other change.

### 5. Entities of the skills

- What a skill puts in the world and that lasts (the dragons, a ring of fire, a band, a crack that spreads) is an entity of one kind, `SkillEntity`, in place of `ProjectileEntity`. It knows its skill, its caster, its footprint (7), what it does at each tick (an action of the skill that sets itself again) and its **detail**: what its skill tells a client to draw it.
- The detail of an entity, an activity or an effect is one message of each skill in the protocol (`oneof` of the skill), filled by a table of the encoder by kind (R0). It holds what the server decides (the point after it is held in the range, the shape of a random cast, the numbers that were fixed at the start), and not what the client works out by a formula.
- A random shape is chosen by the random number of the engine, so a replay gives the same one, and is told as it is: the points of each line, never a seed.
- What changes by time alone is told once (the tick it starts, how it grows) and the client works it out at each frame; a change that the client cannot foresee would be told by an event that changes the detail (not built, 12).

### 6. Effects of the skills

- What happens once (a blast, a strike on an area) is the event `SkillEffect {caster, skill_id, detail}`, written by the action of the skill. The client draws it from its detail, and no longer works it out from the end of an activity.
- It is told to whoever sees its footprint (7) at that tick.

### 7. Footprints and sight

- Every entity has a **footprint**, `Footprint() []spatialgrid.Box`: rectangles that cover all of it (a body: the square of its radius; a static: its shape; a dragon: the box of its body; a ring: one square or a few boxes; a line that bends: a box for each short stretch, as wide as the line). An effect has one too. The skill chooses how close the boxes fit.
- A footprint is **for sight alone**: who is told of the entity. What a skill hits is worked out by the skill on its true shape, and what is drawn by the client from the detail. A footprint that is a little too big only makes someone just outside see it a little early.
- **Sight:** a character sees an entity when its sight touches **any** box of the footprint. When an entity's footprint changes (it moves, it grows), the owners that gain or lose it are told `EntityEnteredSight` or `EntityLeftSight`, and the same when a viewer moves; a client that is told of an entity draws all of it, and the fog dims the part beyond the sight.
- `shared/spatialgrid` gets a grid of boxes (a box filed in every cell it covers, found by an area, in a fixed order), which the zonelayer keeps for its entities, and the delivery for the directory (`WatchersOfMove`). An event of an entity is told to the owners that see its footprint (`AudienceInSightOfBoxes`).
- An activity is told to whoever sees the body of its caster, as today.

Demo, the sight of Bình 200 units around (300, 0), so x from 100 to 500:

1. A ring of fire of radius 128 at (0, 0): its box reaches x = 128, so Bình is told of it and sees all of it, the part before 100 under the fog.
2. A band of fire from (0, 0) to (448, 0) by a caster that Bình does not see: its boxes from 100 on are in the sight, so Bình sees the band; the activity of the caster is not told to Bình.
3. A dragon whose head comes into the sight before its middle: Bình is told when the box of its body touches the sight.

### 8. The client knows each skill

- `client/src/skills/<name>.ts`, one file for each skill, registers a `ClientSkill` in `skills/index.ts`: how it is aimed and pressed, whether it repeats, whether its cooldown starts at the press, what of the activities of the caster refuses it, the activity that a press predicts, its **formulas** (4), and its **look**: how its activities, its entities and its effects are drawn, given the detail that is the latest in the model at each frame.
- `skills/activities.ts` holds the kinds with their tags, the same as the server's, and the helpers (`activityTagged`, `moveRefusedBy`, `skillRefusedBy`).
- `render/activityViews.ts` keeps no kind of its own: it finds the look of the skill of each activity, entity and effect, and calls it; what looks share (a clip cut into frames, a sprite at the feet) is a library that a look calls.
- A press or a walk that an activity refuses is not sent, and the player is told on the line of status; a refusal of the server undoes the prediction and is told the same way.
- `Esc` does nothing in the game: an aim, a walk or a charge is given up only by what the game does (another key, a walk, a release).

### 9. The range of the normal attack

- `skills.normal_attack.min_range_units` (48), and `item.<name>.attack_range_units` of a weapon (the sword 16), added to it: the range is the least range plus the range of the weapon worn, the least range alone with none. It is a formula of the normal attack (4). A rabbit wears none.
- This stays when the samples go.

### 10. Dragon flight that charges

- **Press** the key: the charge starts at once, an activity with the tags `skill, dragon_flight, busy`. Its range grows evenly from `range_units` (400) to `max_range_units` (665) in `charge_milliseconds` (2000), then stays, while the key is held, at most `hold_milliseconds` (3000).
- While it charges, the client of the player draws the circle of the range as it grows and the line of the flight toward the mouse, at each frame; the others see only that the caster charges.
- **Release** the key, or click the left mouse: the dragons fly toward the mouse with the range that the charge reached (the server works it out from the ticks it charged), and the cooldown starts.
- A walk does not break the charge: the caster walks on at `charge_move_speed_percent` (50) of its speed, and the release does not stop the walk. The end of `hold_milliseconds` breaks the charge: its `whenBroken` sets the cooldown to `broken_cooldown_percent` (50) of the cooldown of its formula at that time.
- The repeats of a held key by the system are ignored.
- The dragons are a `SkillEntity`.

### 11. Samples

Shown to the owner, then deleted with their books, words and pictures (only the mechanisms, the range of the weapon and the dragon flight stay):

| Sample | What it shows |
|---|---|
| `charged_blast` | the circle of the charge is part of the activity: only who sees the caster sees it; a walk breaks it with half its cooldown; a second press blasts at once with the part charged; the blast is a `SkillEffect` |
| `growing_blast` | the circle is a `SkillEntity` that grows from `radius_units` to `max_radius_units` while the caster charges: seen by its footprint, by someone who does not see the caster; the blast is a `SkillEffect` |
| `channel_beam` | the channel is an activity (`skill, channel_beam, rooted, broken_by_skill`), and the band is a `SkillEntity` along its line, seen by its footprint; a pulse every `pulse_milliseconds` |

- Each is taught by a book: an active skill by the purple book (`ui/icon/item/active-skill-book`), a passive skill by the blue book (`ui/icon/item/passive-skill-book`). A rabbit drops the books of the samples always.
- Their pictures are taken from the art that is drawn, nothing is drawn by the author: the vortex of `mana-siphon-vortex`, the burst of `hoa-tien-chieu-da` (frames 12 to 48, the clip of the facing from the caster to the point), and the column of `skill-skyfire-torrent` laid along the band.

### 12. Not built, and how it is built when a skill needs it

Each is written in [docs/skill.md](../../docs/skill.md) with the way it is built:

| What | How |
|---|---|
| A skill that hides itself (its activity, its entity or its effect seen by fewer than those who see it) | the skill chooses the audience of what it writes (its group, itself), with the audiences that the state has |
| A skill steered while it runs, that others see (a band that turns with the mouse) | a command of the skill with its own detail, rate-limited; an action that sets the activity or the entity; an event that changes the detail (`ActivityChanged`, `EntityDetailChanged`), told to whoever sees it; the client eases between two |
| A stat that changes a cooldown | a term in `cooldownMilliseconds(caster)` |
| An activity beside another (`Alongside`) | a tag that the helpers read |

## Order

| # | Step |
|---|---|
| 1 | This plan |
| 2 | Activities on the server: the state, the tags, the helpers, the walk moved on, `GiveOrder` deleted, the refusal in `CommandResolved`, `ActivityStarted` and `ActivityEnded` |
| 3 | The numbers in `skills.<name>.*`, public; the formulas in Go and TypeScript with their vectors; `SkillDetail` cut to its ID; the range of the weapon |
| 4 | Footprints: the grid of boxes, the sight by footprint in the zonelayer and in the delivery |
| 5 | `SkillEntity` in place of `ProjectileEntity`, `SkillEffect`, the detail of each skill |
| 6 | The client: one file for each skill with its formulas and its look, `CAST_OF_SKILL` deleted, its own tags, the refusal undone, `Esc` doing nothing |
| 7 | Dragon flight that charges |
| 8 | The samples, their books and pictures; the review of the skills |

All the steps are built in one pull request, passing `make ci` and `make client-ci`.

## Tests

- State: R13 for every activity and for `SkillEntity`, the events, the death that ends the activities.
- The walk, the attack and the dragon flight behave as the design says (the tests that exist pass, changed where the design changed them).
- The formulas: the vectors, from Go and from TypeScript; the range of the attack with a sword and with none.
- Sight by footprint: an entity seen when only an edge of its box is in the sight; seen again and lost when it grows and when the viewer moves; the delivery tells the same as the zonelayer.
- Dragon flight: the range after a charge of 0, 1 and 2.5 s; a walk and the end of the hold set half the cooldown.
- The samples: the circle of `charged_blast` not told to who does not see the caster, the circle of `growing_blast` told to them; the band of `channel_beam` seen without its caster; a blast told by `SkillEffect` to who sees its footprint.
- The encoder tells the events, the activities of a character, the detail of each skill, the refusal.
- Client: the decoder, the tags, the formulas, each skill predicts and the refusal is undone.
- The review: `/skills.json` tells each skill with its numbers, its owners, its activity and its books.
- Benchmarks: the new actions, sight by footprint against sight by point.
- In Chrome: each sample and the dragon flight, with a second client that does not see the caster.
