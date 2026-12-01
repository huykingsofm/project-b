# Sight

What a client is told of a zonelayer: only the entities whose position its character's sight reaches, and the ones that everyone sees. A character sees an entity when the position of the entity is within `sight` units of its body, a circle; the size of the entity does not count. Code: `zonelayer` (`Sees`, `Viewers`, the view and the events of sight), `deliverygame` (the directory and the channels), `client/src/game/decoder.ts` (the state that is given again).

## Rules

| What | Rule |
|---|---|
| Sight | how far a character sees, in units, at most `MaxSightUnits` (8,192): `Character.SightUnits()`, from `world.join.sight_units` (1,024 by default: a screen of the client before it is zoomed) when the world makes it; `SetCharacterSight` changes it and tells the character (`CharacterSightChanged`, told as `SightChanged`) |
| `Sees(at, sight, target)` | the one rule: `target` is within `sight` units of `at`, by the squares of the distances |
| Whole cells | a cell of the grid that lies wholly inside a circle (`SeesWhole`: its farthest corner is within the sight) is taken as it is, and one that lies wholly outside (`SeesSome` is false: its nearest position is not) is left out, without a test of each point; only the cells that the circle cuts are tested point by point. `Points.Cells` gives the cells with their points; `Viewers.Seeing` and `Viewers.Crossing` use the nearest and the farthest sight of the characters of the zonelayer for the same |
| Grid | `zonelayer.GridCellUnits` (256) units a cell; the state keeps each entity in the one cell of its position (`spatialgrid.Points`) and each character in the cell of its body (`Viewers`), to find what a circle reaches without looking at all of it; they are made from the entities and never written |
| Channels | the public channel of the zonelayer (what everyone is told), the channel of the character and of the person; there is no channel of a cell |
| View | `View(tags)` holds the entities that everyone sees, the ones whose position is within the sight of the viewer, and its own body, by ID |
| Visibility | `state.Visibility` of an entity, from its kind (`state.Visible`): `VisibleInSight` (the default) or `VisibleToAll`; the type of a static entity gives it (`visibility` of the entities file, `all` unless it says `sight`) |

## The events

| Event | Audience |
|---|---|
| of an entity that everyone sees | everyone: the public channel |
| of an entity in sight (`EntityMoved`, `EntityHealthChanged`, `EntityDied`, `AttackStarted`, `CharacterEntered`, `CharacterLeft`, `ItemAppeared`, `ItemDisappeared`, the events of a static entity) | `InSightOf(points)`: the characters that see one of the points, by the channel of each: the position of the entity (a move: where it was and where it is; an attack: the two entities; a static entity: its origin); an event about an entity that is seen by all is told to everyone |
| `EntityEnteredSight` | the characters that see the entity now and did not; it carries the whole entity (told as `EntityAppeared`) |
| `EntityLeftSight` | the characters that saw the entity and do not now (told as `EntityDisappeared`) |
| `CharacterSightChanged` | the character |

- When an entity in sight moves, `MoveEntityAlong` tells, after the `EntityMoved`, `EntityLeftSight` and `EntityEnteredSight` to the characters for whom the position before and the position after are not on the same side of their sight. When the entity is a body, its character is told in the same way of what its sight reaches now and did not, and what it no longer reaches. `SetCharacterSight` does the same for a change of sight. Nothing is kept of what each viewer was told: it is worked out from the positions, so an entity that goes in and out of a circle between two ticks is not told, and one that stands on the edge and crosses it again and again comes and goes again and again.
- The client ignores an event of an entity that it does not know; the whole entity comes in `EntityEnteredSight` in the same tick, after.
- The hub takes each event into the directory before it asks where the event goes, so the character that leaves a zonelayer is no longer in it when its own `CharacterLeft` is resolved, and is not told of its own leaving by that zonelayer: it is told of the engine that it goes to, or that it is gone, by the change of what it subscribes to.

## The directory and who is told of a move

- `CharacterDirectory` keeps, for each character, its zone and zonelayer, where its body is and how far it sees (`Viewers` of each zonelayer), from `CharacterEntered`, `EntityMoved` of its body, `CharacterSightChanged` and `CharacterLeft`, and from the published copies when the server starts. The tags of a player are its own, its character's, and the zone and zonelayer of the character.
- The hub resolves the events of a tick before it applies any, so `Game.Resolve` calls `Track` as each event is resolved, and the places are the ones that the zonelayer had when it emitted the event. `ApplyEvent` only returns the players whose claims changed.
- In a move, the cells of the grid that lie wholly inside both circles (the one before and the one after) or wholly outside both are left out; only the characters or the entities of the cells that a circle cuts are tested.
- A move of an entity is told to the characters that see it, which the directory keeps for each entity that has moved (`WatchersOfMove`): `EntityEnteredSight` and `EntityLeftSight` add and take away, and an entry that the directory has not made yet is made by `Viewers` at the first move. When a character enters or leaves the zonelayer the entries are forgotten and made again. The character whose body it is always gets its own move.

## The client

- A state of a zonelayer that is given again (the generation changed) is merged: the zonelayer model keeps its tick, the trail of the player's character, the commands that were resolved and the last attack, and the entities of the state replace the old ones; an entity that the client knew keeps how it moved, when it attacked and was struck, and its last damage (`mergeEntity`).
- The position of the player's character in the state is put in the trail at the tick of the state: the events up to it are not given, and a hole in the trail would make the prediction wrong for the ticks in it.
- What the static entities block, and what is made from it (the grid of the way finder, the sprites), is made again only when the static entities of the state are not the same as before (`staticsSignature`).
- An entity that leaves the sight and comes into it in one tick is taken off and put back in the same tick: the model keeps what it was in `ZoneLayerModel.gone`, which is emptied when the tick changes, so its move is not lost.
- The zoom is not limited by the sight: a screen zoomed out shows ground beyond what the character sees, where no character or item is drawn, which is how the edge of the sight is seen.

## Not built

- Sharing the sight between characters of a group.
- Levels of detail (required and excluded tags of an audience), the loading state of a new entity, and a command or an action that changes the sight of a character.
- Telling the entering and leaving only every few ticks, which would make an entity come into sight late and spare the work of each move.

Benchmarks: [sight](benchmark/sight.md).
