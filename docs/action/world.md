# World actions

State: [`state/world`](../../server/game/sim/state/world): private messages between players, the character that each player plays, and the groups. Registry: `sim.ActionRegistry[*worldstate.State]`. Conventions, keys and priorities: [index](index.md).

## WorldChatPrivateSendAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldChatPrivateSendCommand{FromID, ToID, Text}`
- Fields: `FromID`, `ToID` (`PlayerID`), `Text`
- Steps:
  1. `SendPrivateMessage`: kept in the table of private messages (last 1000, found by sender and receiver); the events get the message with the real time of its tick (`UnixMsAt`, from the clock of the world; 0 when it has none).
- Example: tick 5, player 10 sends "psst" to player 20; the world records it at tick 5; no zone or zonelayer sees it.

## WorldCharacterCreateAction

- Kind: message
- Priority: `PriorityIntent`
- Fields: `Template` ([monster](../monster.md)), `Group` (0: none), `SpawnerID`, `ZoneLayerID`, `At`
- Sent by: [`ZoneLayerSpawnerSpawnAction`](zonelayer.md#zonelayerspawnerspawnaction); dropped if not delivered
- Steps:
  1. `NewCharacterID`: the character gets the next ID of the world.
  2. `NewCharacterOfTemplate`: the character of the template, in the group that the world keeps (made when it is not there yet); a template that makes none is logged and nothing is sent.
  3. A [`ZoneLayerCharacterEnterAction`](zonelayer.md#zonelayercharacterenteraction) with the character and `At` goes to the zonelayer.
- Example: a spawner asks for a rabbit at (900, 800): the world gives it the character 41 in the group of the spawner; the zonelayer puts it there.

## WorldCharacterForgetAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `CharacterID`
- Sent by: [`ZoneLayerCharactersRemoveAction`](zonelayer.md#zonelayercharactersremoveaction) (dropped if not delivered), and by [`WorldPlayerJoinAction`](#worldplayerjoinaction) when its character cannot be delivered to the zone
- Steps:
  1. `ForgetCharacter`: the player that played the character is forgotten and told (`PlayerLeft`); nothing happens for a character that the world does not know. Its items left the world with its `Character`, in the zonelayer that took it out.
- Example: the character 1 of a temporary account is played by the player 5; it leaves the world; the player 5 has no character, and the next character that the world gives is not 1.

## WorldPlayerJoinAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `WorldPlayerJoinCommand{PlayerID, Name}`
- Fields: `PlayerID`, `Name`
- Config (sample content, R2): `player.stats.*` (the stats: [skill](../skill.md); the sight, in units, is `player.stats.sight_units`: [sight](../sight.md)), `player.skills` and the numbers of each skill, `player.skill.<name>.<number>`, and the ranges and the reaction of its auto mode, `player.auto.activity_range`, `.engage_range`, `.chase_range` and `.reaction_ticks` ([monster](../monster.md#auto-mode-of-a-person))
- Steps:
  1. Nothing happens when the world knows no zone: there is nowhere to enter.
  2. `JoinPlayer`: the player gets the next character ID (one above the last given, never given twice), kept with its name, and is told (`PlayerJoined`). A player that has a character already gets that one, and is told again: so a player is never in the world twice.
  3. A new character, with the player as its `PlayerID` and the values of the config, is sent to the first zone in a [`ZoneCharacterEnterAction`](zone.md#zonecharacterenteraction). If the message cannot be delivered the world forgets the character again ([`WorldCharacterForgetAction`](#worldcharacterforgetaction)).
- Example: the player 5 joins as "An": the world gives the character 1 and tells the player 5; the first zone puts the character in a zonelayer. The player joins again: told again that it plays 1, and nothing else happens.

## WorldClockSyncAction

- Kind: system
- Priority: `PrioritySystem`
- Command: `WorldClockSyncCommand{UnixMs}`, sent by what is outside the game (`clockgamecluster.ClockSyncer`, [server](../server.md#the-real-time))
- Fields: `UnixMs` (the real time now, in milliseconds since 1970)
- Steps:
  1. `SyncClock`: the clock of the world is the time sent at the tick the action runs in (`state.Clock{UnixMs, Tick}`). The real time of any tick is worked out from it, in the ticks of the world (`UnixMsAt`): what a client is told of a time (R9).
- Example: ticks of 50 ms, the time 1,800,000,000,000 at tick 100: a message sent at tick 120 is told as sent at 1,800,000,001,000.

## WorldHiddenAddAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldHiddenAddCommand{}`, which the world file sends when it makes the world
- Config: `hidden.tick_milliseconds` (the length of a tick of the hidden engine, 1 to 3,600,000)
- Steps:
  1. Nothing when the world has a hidden engine already.
  2. `RequestCreateEngine` with the tag `TagHidden` and the state of a hidden engine of this world (`Context.Self`) with no character, ticking every `hidden.tick_milliseconds`, with the clock of the world. The world keeps its ID when the cluster answers (`State.HandleDirective`, `HiddenID()`), not here (R12).
- Example: tick 1 the command; the cluster makes the hidden engine and answers; at tick 2 the world knows it, and a zonelayer that hides a character reads its ID from the published world ([hidden](hidden.md)).

## WorldZoneAddAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldZoneAddCommand{Tiles, Statics, TickMs}`
- Fields: `Tiles` (the map; copied with `Clone`), `Statics` (the static entities that each zonelayer of the zone starts with), `TickMs` (the length of a tick of the zone)
- Steps:
  1. `RequestCreateEngine` with the tag `TagZone` and a zone state of this world (`Context.Self`) on the map, with the clock of the world (the real time of this tick, at the tick 0 of the zone). The world lists the zone when the cluster answers, not here (R12): `State.HandleDirective` takes the answer.
- Example: tick 1 the command; the cluster makes the zone and answers; at tick 2 the world lists it.

## WorldZoneSpawnerAddAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldZoneSpawnerAddCommand{ZoneID, Place}`
- Fields: `ZoneID`, `Place` (species, center, radius)
- Config: `monster.rabbit.spawner.max_alive`, `monster.rabbit.spawner.refill_every_milliseconds`, and the `monster.rabbit.*` variables of the monsters ([monster](../monster.md))
- Reads: the published zone (for its tick); when it is not there yet, `ToSelf` for the next tick
- Steps:
  1. Does nothing, with a warning, when the world does not list the zone or the species has no definition.
  2. Makes the template of the monster, the limits that the configuration gives (in ticks of the zone) and a group that the world registers (`RegisterGroup`), and sends them to the zone as [`ZoneSpawnerAddAction`](zone.md#zonespawneraddaction), with `onfail.Retry`.

## WorldZoneExitAddAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldZoneExitAddCommand{FromZoneID, Area, ToZoneID, Arrival}`
- Fields: `FromZoneID`, `Area` (in units), `ToZoneID`, `Arrival` (in units, in `ToZoneID`)
- Steps:
  1. When the world lists both zones, sends [`ZoneExitAddAction`](zone.md#zoneexitaddaction) to `FromZoneID`; dropped if not delivered. Another zone is not joined: nothing happens.
- Note: one way. To join two zones both ways, two commands.

