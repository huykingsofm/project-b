# Sight

What a client is told of a zonelayer: only the entities in the cells that its character's sight reaches, and the ones that everyone sees. Code: `zonelayer` (the cells and the view), `deliverygame` (the tags and the channels), `client/src/game/decoder.ts` (the state that is given again). Design: [decisions](../plan/en/decisions.md#sight-what-a-client-holds-and-what-it-is-told-phase-3); the grid: [entity](entity/entity.md#finding-entities-in-an-area).

## Rules

| What | Rule |
|---|---|
| Cell | a square of `zonelayer.GridCellUnits` (256) units of the grid of the zonelayer; `state.CellRef` is its column and row, `Pack()` is one number of it |
| Sight | how far a character sees, in units, at most `MaxSightUnits` (8,192: a subscription is the square of the sight in cells, so it is bounded): `Character.SightUnits()`, from `world.join.sight_units` (1,024 by default: a screen of the client before it is zoomed) when the world makes it; `SetCharacterSight` changes it and tells the character (`CharacterSightChanged`, told as `SightChanged`) |
| Anchor | the cell that the subscription of a viewer is centred on, `CellTagKind`; it is the cell of the viewer's body until the body is two cells or more from it (`NextSightAnchor`), and then the cell it is in, so a body on the border of a cell does not change what it subscribes to at each step |
| Subscription | the cells within `SightRadiusInCells(sight)` = `ceil(sight / 256) + 1` of the anchor (`SightArea`): 11 by 11 cells for 1,024 |
| Channels | the public channel of the zonelayer (what everyone is told), the channel of the character and of the person, and one channel for each cell of the subscription (`cellChannelKind`, ID the cell packed) |
| View | `View(tags)` holds the entities that everyone sees (a column of the table finds them), the entities that touch a cell of the subscription (`EntityIDsInArea`) and the viewer's own body, by ID; a viewer with no cell in its tags holds the first and the last |
| Visibility | `state.Visibility` of an entity, from its kind (`state.Visible`): `VisibleInSight` (the default) or `VisibleToAll`; the type of a static entity gives it (`visibility` of the entities file, `all` unless it says `sight`) |

## The events

| Event | Audience |
|---|---|
| of an entity that everyone sees | everyone: the public channel |
| of an entity in sight (`EntityMoved`, `EntityHealthChanged`, `EntityDied`, `AttackStarted`, `CharacterEntered`, `CharacterLeft`, `ItemAppeared`, `ItemDisappeared`) | `InSightOf(area)`: the channels of the cells that the area touches; `AttackStarted` is told to everyone when either entity is seen by all |
| `EntityEnteredCells` | `InCells`: the cells that the entity touches now; it carries the whole entity (told as `EntityAppeared`) |
| `EntityLeftCells` | `InCells`: the cells that the entity touched and does not now (told as `EntityDisappeared`) |
| `CharacterSightChanged` | the character |

- When the cells that an entity in sight touches change in a move, `MoveEntityAlong` tells, after the `EntityMoved` and in this order, `EntityLeftCells` for the cells it left and `EntityEnteredCells` for all the cells it is in. A viewer that sees only a cell that was left drops the entity; one that sees a cell that the entity is still in gets it again, as it is, from the second, so it never loses an entity that it should hold.
- An event for several channels that a client subscribes to is in its frame once: the hub leaves it out of every block of the connection but the first that holds it. It carries its number in the tick all the same, and the client still drops a copy.
- The client ignores an event of an entity that it does not know; the whole entity comes in `EntityEnteredCells` in the same tick, after.

## The tags and the directory

- `CharacterDirectory` keeps, for each character, its zone and zonelayer, its anchor and its sight, from `CharacterEntered` (position and sight), `EntityMoved` of its body (`followBody`), `CharacterSightChanged` and `CharacterLeft`, and from the published copies when the server starts. The tags of a player are its own, its character's, and the zone, zonelayer, cell and sight of the character.
- `ApplyEvent` returns the players whose tags changed: for a move, only when the anchor moves. The hub then asks `ChannelsOf` again, and the client is told `Subscribed` with a new generation, asks for a state, and keeps the frames after it ([delivery](delivery.md#rules)).

## The client

- A state of a zonelayer that is given again (the generation changed) is merged: the zonelayer model keeps its tick, the trail of the player's character, the commands that were resolved and the last attack, and the entities of the state replace the old ones; an entity that the client knew keeps how it moved, when it attacked and was struck, and its last damage (`mergeEntity`).
- The position of the player's character in the state is put in the trail at the tick of the state: the events up to it are not given, and a hole in the trail would make the prediction wrong for the ticks in it.
- What the static entities block, and what is made from it (the grid of the way finder, the sprites), is made again only when the static entities of the state are not the same as before (`staticsSignature`).
- An entity that leaves a cell and comes into the next in one tick is taken off and put back in the same tick: the model keeps what it was in `ZoneLayerModel.gone`, which is emptied when the tick changes, so its move is not lost.
- The zoom is not limited by the sight: a screen zoomed out shows ground beyond what the character sees, where no character or item is drawn, which is how the edge of the sight is seen.

## Not built

- A state for each cell: a viewer is given the whole view of its subscription when it moves. Asking only for the cells that are new, and being told the area that a state covers, is for when a zonelayer holds so many entities that the whole view costs: [grid](benchmark/grid.md#results), [sight](benchmark/sight.md).
- Levels of detail (required and excluded tags of an audience), the loading state of a new entity, and a command or an action that changes the sight of a character.
