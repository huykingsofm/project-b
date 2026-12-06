# Prediction

Status: the structure and the move are built (2026-11-30): the ack, the clock, the view and the log with the move and the stand as kinds, and the easing; the cooldown of a cast and the projectile are built on the client (2026-12-05): a cast starts its cooldown and its swing at once, and a projectile the player throws flies at once and is taken over by the server's (steps 4 and 5); hits under lag wait. The goal is one system that predicts whatever the player does, so that nothing the player does waits for the round trip: moving, which is built, and the blow, the skill and the projectile, which are coming. [R8](../rule/r08-player-first.md) says what it is for, and [client.md](client.md) and [move-and-attack.md](move-and-attack.md) say what is built.

## Scope

What is built from this design is the structure that a kind plugs into, and the move as its first kind. The blow, the skill and the projectile are not built now: the design only keeps room for them, so that each is added by writing a rule and an entry of a table, and nothing that exists changes ([R0](../rule/r00-solid.md), [R4](../rule/r04-essentials-built-now.md)).

## The problem

The client shows only what the server says, so every input waits a round trip and a tick before the player sees it.

| What | Today | With a ping of 100 ms and a tick of 50 ms |
|---|---|---|
| A click to move | the character starts when the first `EntityMoved` comes | 100 to 150 ms after the click |
| A way planned from the position the client read | the server begins it from where the character is when the command arrives | the start is 2 to 3 ticks off, about 20 to 30 units; at a corner the way stops short |
| A blow | the swing is played at once, the hit and the damage wait | the swing is predicted, its cooldown is not |
| A skill that is aimed from the position the player sees | the server resolves it from where the character is | the aim is off by the same ticks |
| A projectile (not built) | it would appear after the round trip, and move in jumps of a tick | 100 to 150 ms late, then 20 units at a time |

The walk of the character was the first case. The client works out the way from a position that is behind the server, and the server cannot know that. The fix that is built (a margin, the points on the stretches, sending a stopped character on) is for the move alone; a blow or a projectile needs the same thing again, so the fix is made once.

## What it is made of

Five ideas, each of which holds for every kind of thing:

1. **A rule has one source.** Whatever the client predicts, it predicts with the rule that the server uses, and the two cannot differ unseen: the rule is a function of the state and of the command, written in Go and in TypeScript, and the walks (or the hits, or the flights) that Go makes are replayed by the client ([client.md](client.md), `walkVectors`). A rule is an entry of a table by the kind of command (R0), so a new kind is a new entry.
2. **Two states, and a view over them.** The model of the world is what the server said (`world`), changed only by its events and states. The prediction is a list of what the client did and the server has not said yet, applied over the model. The screen and the way finder read the **view**, which is the model with the predictions over it; they never read the model alone.
3. **A command has a number, and the server says what became of it.** `GameCommand.seq` exists. The server tells the client, for each command, the tick it took effect at and how it ended (taken, refused, taken in part). The client drops a prediction when it is told, and plays the ones that are left again over the new model: that is the reconciliation.
4. **The client runs ahead by what the server will be at when the command arrives.** It keeps a clock of the server (the tick it is at, the round trip). What the player does is worked out from the state at the tick the command will reach the server, which is a one-way delay ahead of what the client has been told; the server, which starts from the true state on arrival, then begins where the client began. This is what a way planned from a stale position needs.
5. **What is wrong is mended by the kind of what it is.** A position that is off is eased back over a few ticks and not snapped, unless it is far off. A thing with a result (damage, a kill, an item) is never predicted as a result: the client shows the start of it (the swing, the cast) and waits for the server for what came of it ([move-and-attack.md](move-and-attack.md)).

## The parts

```
input ─► command (seq) ─► send ───────────────► server: command → action → events
            │                                        │
            ▼                                        ▼
        predict: rule by kind, over the view     events + acks (what became of seq N)
            │                                        │
            ▼                                        ▼
   ┌── view = model + pending predictions ◄── reconcile: drop the acked, play the rest again
   │        ▲
   │        └── clock: the tick of the server now, the round trip
   ▼
 render, way finder, aim (read the view, never the model alone)
```

| Part | Where | Does | Knows nothing of |
|---|---|---|---|
| Clock | client, `predict/` | the tick the server is at and the round trip, from `Pong` and the ticks of the frames | what a command is |
| Prediction log | client, `predict/` | the commands sent and not acked: seq, kind, the state it began from, the tick it is predicted to take effect at | the screen |
| Rules | client `game/` and server, one table by kind | `apply(view, command, tick)`: what the command does to the view; the same function as the server's | the network |
| View | client, `predict/` | the model with the log played over it; gives an entity at a time (for the screen) and the state at a tick (for the planner) | how the log was made |
| Reconcile | client, `predict/` | on a frame and an ack: drops what the server has said, plays the rest again, and says how far the view moved | the screen |
| Smoother | client, `predict/` | makes the drawn character follow the place the prediction says, taking the difference away by walking at a share of its speed, never going back, and never into a wall | what caused the difference |
| Arrival bias | client, `predict/` | the average of how many ticks later the server took each of the last k commands than worked out, added to the next | the kind of command |
| Ack | server, adapter of the game | a private event for the player for each command that carries a number: seq and the entities it made; the tick is the one of its frame | the client |

A layer uses the one below through an interface that the caller defines ([R1](../rule/r01-layer-dependency.md)): `predict` defines what it needs of a rule, and `game` fills the table.

## Kinds

| Kind | Predicted at once | Only the server says | A mistake is mended by | Foreseen use |
|---|---|---|---|---|
| Move of the character | the walk, from the view at the tick of arrival | where it ended, a wall that stopped it | easing the position; a far error is a snap | built (the walk rule) |
| Normal attack, a skill | the swing, the cast bar, the start of the cooldown, the facing | the hit, the damage, whether it was in range, the cooldown that counts | the cooldown is the server's word when it differs; the swing is not taken back | built: the swing, the facing and the cooldown at once, mended by the server's word |
| Projectile | an entity with a temporary ID that flies by the rule `position(origin, direction, speed, tick)` | whether it hit, what it hit, when it ends | the real entity of the server **takes over** the temporary one (matched by seq): the same flight, so no jump; a cast that made nothing makes it vanish | built (dragon flight) |
| Standing effect, a buff | the icon and the animation | the numbers it changes | removed when the server does not confirm | phase 5 |
| What another does | nothing: it is shown a tick or two behind, between two states (interpolation), or on a rule it has told (a projectile, a patrol) | all of it | none: it is not guessed | built (the client interpolates) |
| An item, a market, the world | nothing ([R8](../rule/r08-player-first.md): it waits for the server) | all of it | none | later |

A thing that moves by a rule is told once (its start tick, its origin, its direction, its speed) and is not told in every tick, so it costs the wire less than a move does today. This is for what a rule can say, not for what a player steers.

## What it needs from the server (the owner decides, [R5](../rule/r05-pattern-exemplar.md))

1. **An ack for each command that carries a number** (built). A private event for the player, `CommandResolved{seq, entity_ids}`, told by the action that the command runs (the move in its first run, the action of a skill when it is cast): the tick of the frame that holds it is the tick the command took effect in, and the IDs are the entities it made (a projectile), so that the client can match a temporary entity with the real one. A command that an activity of the character refuses is told with `refused_by_activity_kind`, and the client undoes what it predicted ([skill activities](skill-activities.md)); one that the gateway refuses has a `Refusal` and no ack. It uses the private channel of the player. `ZoneLayerCharacterMoveToCommand` and `ZoneLayerCharacterSkillCastCommand` carry `Seq`.
2. **No new field in a `Pong`.** The round trip comes from the `Ping` the client sends and the `Pong` that comes back (the client's own time is in it), and the tick that the server is at comes from the frames, which carry it; `Connection` pings at once and every second, and keeps the shortest of the last eight round trips.
3. **A rule that is a function.** What a command does (the walk, a flight) is written once as a function of the state and the command, called by the action; the client's table has the same function.
4. **A command that says what it was planned from, and nothing else.** The server never takes a position or a result from the client. A command may carry the tick the client planned it at, so that the server can say in the ack how far the plan was from the truth; whether the server also rewinds for a hit is open (below).
5. **Hits under lag** (phase 4, already planned): how far the server trusts the client. This design leaves it open; it only needs the ack to tell the client what the server decided.

## What it needs from the client

1. A `predict` layer between `world` and `render` (the data flow of [client.md](client.md) gets the view between the model and the screen).
2. The way finder plans from the view at the tick of arrival; the margin and the sending of a stopped character on (`app/walking.ts`) stay as the net for what the prediction does not foresee, and they work on the view.
3. The rules of the game (`game/`) are a table by kind of command, each with its test against the vectors of Go.
4. A clock, a log, the view and the reconcile, each tested alone in Node.

## How it is tested

- **Vectors:** for each rule, the server writes the cases and the client replays them (as `walkVectors` does for the walk).
- **A model of the network:** the integration tests have a slow connection (`test/integration`). They measure, for a click, the time to the first move the player sees (it must be 0 ms with prediction), how far the view moves when the server answers (the size and the number of corrections), and whether the character ends where the server says.
- **A rule that differs** is found by the vectors, not by a player.

## A new kind is added, and nothing else changes

A kind (a blow, a skill, a projectile, a buff) brings, and only brings:

| It brings | Where | Needs a change of |
|---|---|---|
| The rule: a function of the view and the command | client `game/` and server, one function in each | nothing that exists |
| An entry in the table of rules, by the kind of command | client `game/` | nothing: the table is open |
| What it predicts, what only the server says, and how a mistake is mended (the row of the table of kinds above) | this document | nothing |
| The vectors of its rule | server writes them, client replays them | nothing |
| What the ack carries for it, when it makes an entity (the IDs) | the field `entities` of `CommandResolved`, which already holds a list | nothing |

The log, the clock, the reconcile, the view and the easing know no kind: they take a command by its number and ask the table for its rule. A kind that cannot be predicted at all is an entry with no rule, which the log leaves alone, so the player's own blow that the server refuses is only ever drawn as the swing.

## Order of the work

Steps 1 to 3 are the structure and the move. Steps 4 to 6 wait until the blow, the skill and the projectile are built on the server; the design for them is the table above and the rule for the kind.

| # | Step | What it gives | Depends on |
|---|---|---|---|
| 1 | The ack and the clock: `CommandResolved`, the round trip from `Pong`, the `Clock` of the client (built) | the numbers that every kind needs | nothing |
| 2 | The view and the log, with the move as the first kind (built: `Predictor`, `MoveRule`, `StandRule`, the scene and `Intent` use it) | the character starts at once; the way is planned from the tick of arrival; `Walking` stays as the net | 1 |
| 3 | The smoothing of the view and the arrival bias (built: `Smoother`, `ArrivalBias`) | no snap and no step back for a difference of less than two tiles; a clock that is always off is put right | 2 |
| 4 | The swing and the cooldown of the attack as a kind (built: `SkillCooldowns`, `Casting`) | the first thing that is not a move, with its test | 2 |
| 5 | The projectile as a kind (a rule-driven entity, the takeover; built: `OwnProjectiles`, every cast carries `seq` and is answered once) | the case that needs the ID and the rule | 1, 2, and a projectile on the server |
| 6 | Hits under lag | what the server does with a hit that was seen late | phase 4 |

## Choices of the owner

| Choice | Options | Proposed |
|---|---|---|
| Where a rule has its source | a function in Go and one in TypeScript with vectors; or the Go code compiled to WebAssembly for the client | vectors now (decided for the walk), the WebAssembly if the rules grow so much that two copies cost more than the build |
| Whether the server rewinds | none: it starts a command from the true state; or it keeps a few ticks of the state and starts from the tick the client planned at | none for the move (the client is ahead by the one-way delay instead); open for a hit, with phase 4 |
| What a command says of its plan | nothing; or the tick it was planned at | the tick, for the ack and the metrics; the server never trusts a position |
| How a mistake is mended | snap; or ease over some ticks; or roll back and play again with no easing | walk it away at a share of the speed of the character (built: `Smoother`, tau 3 ticks, floor 0.5, extra 0.5, snap beyond 2 tiles): the numbers are shares, ticks and tiles, so a speed or a radius that changes needs no change; the settings may later be variables that the server tells |
| How far ahead the client runs | exactly the one-way delay; or more, to hide jitter | the one-way delay and a margin of one tick, kept by the clock |
| How many things are predicted | only the player's own character and what it made; or everything near | only what the player did; others are interpolated, never guessed |
| Whether an ack is for every command | every one; or only the ones that can differ from the prediction | every one: it is the way a prediction is ever dropped |

## Risks

- **A prediction that is wrong often looks worse than none.** The rule must be exact (the vectors), and an error must be small and eased; the metric above is how it is known.
- **The cost of playing the log again** is a few commands each frame; it is measured with the benchmark of the client.
- **A rule that has no function to share** (a rule written inside an action) must be made a function first, which is a change of the server.
- **The temporary entity of a projectile** needs the ID rule of [ids](../../docs/ids.md) not to clash: a temporary ID is never one the server can give.
- **A client that cheats by predicting** gains nothing: the server decides everything from the true state, and the ack is the only way a prediction is confirmed.
