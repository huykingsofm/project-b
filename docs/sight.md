# Sight

What a client is told of a zonelayer: only the entities of which its character's sight reaches a part, and the ones that everyone sees. A character sees an entity when a position of the footprint of the entity is within `sight` units of its body, a circle: an entity is seen as soon as a part of it is. A character that is in a group that shares its sight sees also what the other characters of the group see, each by its own sight and no more: what a character sees because of the group is not shared again. Code: `zonelayer` (`Sees`, `Viewers`, the view and the events of sight), `deliverygame` (the directory and the channels), `client/src/game/decoder.ts` (the state that is given again).

## Rules

| What | Rule |
|---|---|
| Sight | how far a character sees, in units, at most `MaxSightUnits` (8,192): `Character.Stats().SightUnits`, from `player.stats.sight_units` (1,024 by default: a screen of the client before it is zoomed) when the world makes it; `SetCharacterStats` changes it with the other stats and tells whoever sees the body (`CharacterPublicChanged`, `CharacterGroupChanged` and `CharacterOwnChanged`, told as `PublicChanged`, `GroupChanged` and `OwnChanged`; [skill](skill.md)) |
| Auto mode | a character in auto mode goes after, and goes on after, only what its own sight reaches ([monster](monster.md)) |
| Footprint | the rectangles that cover all of an entity, and may cover a little more (`state.Footprint`, `state.FootprintOf`): the bounding box of a body, an item, a corpse or a static entity, and for a skill entity what its detail says (`Footprint(at)`): the squares of the dragons along their body, from where they are back to `body_units` behind, the square of the ring as grown at its last step, a box for each stretch of 64 units of a band, as wide as the band. A skill effect has one too (the square of the circle of a blast). It is for sight alone: what a skill hits is worked out on its true shape |
| `SeesFootprint(at, sight, footprint)` | the one rule: the nearest position of one of the rectangles is within `sight` units of `at`, by the squares of the distances (`SeesSome`) |
| Group | `state.Group` (`ID`, `ShareSight`): the world keeps the groups (`AddGroupIfMissing`, a group shares its sight when it is made) and gives the one that a character joined with, which comes from `CreateCharacter.group_id` (0: none), to the character when the world makes it (`Character.Group()`). A character is in one group at most. The characters that are in no group, or in one that does not share, see by themselves |
| Sight owner | whose sight an entity is seen by (`state.SightOwner`): the group, when the character is in one that shares its sight, or the character itself. `Viewers` files each character with its group, and `Seeing` gives the characters whose own sight reaches a position, with the owner of each |
| Whole cells | a cell of the grid that lies wholly inside a circle (`SeesWhole`: its farthest corner is within the sight) is taken as it is, and one that lies wholly outside (`SeesSome` is false: its nearest position is not) is left out, without a test of each point; only the cells that the circle cuts are tested point by point. `Boxes.Cells` gives the cells with the footprints filed in them, and `Points.Cells` the cells with the characters; `Viewers.Seeing` and `Viewers.Crossing` use the nearest and the farthest sight of the characters of the zonelayer for the same |
| Grid | `zonelayer.GridCellUnits` (256) units a cell; the state keeps each entity in every cell that its footprint touches (`spatialgrid.Boxes`) and each character in the cell of its body (`Viewers`), to find what a circle reaches without looking at all of it; they are made from the entities and never written |
| Channels | the public channel of the zonelayer (what everyone is told), the channel of the character and of the person, and the channel of the group for a character whose group shares its sight; an event of what a group sees goes to its channel once, whoever of the group sees it, and a block is built once for all the connections of the group; there is no channel of a cell |
| Client | the view and the event of a character that comes into sight tell the stats, `sight_units` of them, and `shares_sight` (`EntityView.Stats`, `SharesSight`), so a client can draw the circles of its group ([client](client.md)) |
| View | `View(tags)` holds the entities that everyone sees, the ones whose position is within the sight of the viewer or of a character of its group that shares its sight, and its own body, by ID |
| Visibility | `state.Visibility` of an entity, from its kind (`state.Visible`): `VisibleInSight` (the default) or `VisibleToAll`; the type of a static entity gives it (`visibility` of the entities file, `all` unless it says `sight`), and so does the template of a character for its body and its corpse (`monster.rabbit.stats.visibility`). An entity that all see is in every view, its events go to everyone, and neither distance nor group matters; it costs a message to every connection each time it moves, so it is for a few (a boss), not for a crowd |

## The events

| Event | Audience |
|---|---|
| of an entity that everyone sees | everyone: the public channel |
| of an entity in sight (`EntityMoved`, `EntityHealthChanged`, `EntityDied`, `AttackStarted`, `ActivityStarted`, `ActivityEnded`, `CharacterEntered`, `CharacterLeft`, `ItemAppeared`, `ItemDisappeared`, `SkillEntityAppeared`, `SkillEntityDisappeared`, the events of a static entity) | `InSightOf(areas)`: the characters that see a part of one of the areas, by the channel of each: the footprint of the entity (a move: where it was and where it is; an attack: the two entities); an event about an entity that is seen by all is told to everyone |
| `EntityEnteredSight` | the owners that see the entity now and did not; it carries the whole entity (told as `EntityAppeared`) |
| `EntityLeftSight` | the owners that saw the entity and do not now (told as `EntityDisappeared`) |
| `CharacterPublicChanged` | whoever sees the body, as its other events (everyone when the body is seen by all, before or after) |
| `CharacterGroupChanged`, `CharacterGroupLeft` | the other characters of the group in the zonelayer (`Characters`), in sight or not |
| `CharacterOwnChanged`, `CharacterStatChanged` | the character (`Characters`); the directory follows its sight from them |

- When an entity in sight moves, `MoveEntityAlong` tells, after the `EntityMoved`, `EntityLeftSight` and `EntityEnteredSight` to the owners for whom the footprint before and the footprint after are not on the same side of their sight. A skill entity that changes without moving (a ring that grows) tells the same (`ChangeSkillEntity`). A group sees a position when a character of it does, so a group is told that it gained an entity only when no other character of it saw it, and that it lost it only when no other still sees it. When the entity is a body, its character is told in the same way of what its sight reaches now and did not, and what it no longer reaches. `SetCharacterStats` does the same for a change of sight, and so do a character that enters a zonelayer and one that leaves it, for the group that it is in (an owner that is a character alone is given its view, and told nothing). Nothing is kept of what each viewer was told: it is worked out from the positions, so an entity that goes in and out of a circle between two ticks is not told, and one that stands on the edge and crosses it again and again comes and goes again and again.
- The client ignores an event of an entity that it does not know; the whole entity comes in `EntityEnteredSight` in the same tick, after.
- The hub takes each event into the directory before it asks where the event goes, so the character that leaves a zonelayer is no longer in it when its own `CharacterLeft` is resolved, and is not told of its own leaving by that zonelayer: it is told of the engine that it goes to, or that it is gone, by the change of what it subscribes to.

## The directory and who is told of a move

- `CharacterDirectory` keeps, for each character, its zone and zonelayer, where its body is, how far it sees and the group whose sight it shares (`Viewers` of each zonelayer), from `CharacterEntered`, `EntityMoved` of its body, `CharacterOwnChanged` (the sight, which `CharacterEntered` does not carry) and `CharacterLeft`, and from the published copies when the server starts. The tags of a player are its own, its character's, and the zone and zonelayer of the character.
- The hub resolves the events of a tick before it applies any, so `Game.Resolve` calls `Track` as each event is resolved, and the places are the ones that the zonelayer had when it emitted the event. `ApplyEvent` only returns the players whose claims changed.
- In a move, the cells of the grid that lie wholly inside both circles (the one before and the one after) or wholly outside both are left out; only the characters or the entities of the cells that a circle cuts are tested.
- A move of an entity is told to the owners that see it, which the directory keeps for each entity that has moved (`WatchersOfMove`): `EntityEnteredSight` and `EntityLeftSight` add and take away, and an entry that the directory has not made yet is made by `Viewers` at the first move. When a character enters or leaves the zonelayer the entries are forgotten and made again. The character whose body it is always gets its own move.

## The client

- A state of a zonelayer that is given again (the generation changed) is merged: the zonelayer model keeps its tick, the trail of the player's character, the commands that were resolved and the last attack, and the entities of the state replace the old ones; an entity that the client knew keeps how it moved, when it attacked and was struck, and its last damage (`mergeEntity`).
- The position of the player's character in the state is put in the trail at the tick of the state: the events up to it are not given, and a hole in the trail would make the prediction wrong for the ticks in it.
- What the static entities block, and what is made from it (the grid of the way finder, the sprites), is made again only when the static entities of the state are not the same as before (`staticsSignature`).
- An entity that leaves the sight and comes into it in one tick is taken off and put back in the same tick: the model keeps what it was in `ZoneLayerModel.gone`, which is emptied when the tick changes, so its move is not lost.
- The zoom is not limited by the sight: a screen zoomed out shows ground beyond what the character sees, where no character or item is drawn, which is how the edge of the sight is seen.

## Not built

- A skill that hides its caster or what it puts in the world from some viewers: sight asks only footprints ([skill](skill.md#not-built-yet)).
- Levels of detail (required and excluded tags of an audience), the loading state of a new entity, and a command or an action that changes the sight of a character.
- Telling the entering and leaving only every few ticks, which would make an entity come into sight late and spare the work of each move.

Benchmarks: [sight](benchmark/sight.md).
