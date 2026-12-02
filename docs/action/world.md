# World actions

State: [`state/world`](../../server/game/sim/state/world): private messages between players, inventories of characters, and the character that each player plays. Registry: `sim.ActionRegistry[*worldstate.State]`. Conventions, keys and priorities: [index](index.md).

## WorldChatPrivateSendAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldChatPrivateSendCommand{FromID, ToID, Text}`
- Fields: `FromID`, `ToID` (`PlayerID`), `Text`
- Steps:
  1. `SendPrivateMessage`: kept in the table of private messages (last 1000, found by sender and receiver); the events get the message with its tick.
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

## WorldCharacterItemAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `CharacterID`, `ItemID`, `Count`, `FromZoneLayerID`, `At`, `Expiry`
- Config: `world.inventory.slots`, `world.inventory.stack_limit` (see [item](../entity/item.md#inventory-world))
- Sent by: [`ZoneLayerCharacterItemPickupAction`](zonelayer.md#zonelayercharacteritempickupaction); dropped if not delivered
- Steps:
  1. `AddItemToCharacter`: fills the slots that hold the kind, then empty slots; the events get what was added.
  2. What does not fit goes to `FromZoneLayerID` in a [`ZoneLayerItemEntityAddAction`](zonelayer.md#zonelayeritementityaddaction) with the same place and expiry.
- Example: slots of 99, one holds 90 of kind 7; a stack of 20 arrives: that slot 99, an empty slot 11, nothing returns. With every slot full, all 20 return.

## WorldCharacterForgetAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `CharacterID`
- Sent by: [`ZoneLayerCharactersRemoveAction`](zonelayer.md#zonelayercharactersremoveaction) (dropped if not delivered), and by [`WorldPlayerJoinAction`](#worldplayerjoinaction) when its character cannot be delivered to the zone
- Steps:
  1. `ForgetCharacter`: the inventory and its items are forgotten, and the player that played the character is forgotten and told (`PlayerLeft`); nothing happens for a character that the world does not know.
- Example: the guest 1 holds 4 of kind 7 and is played by the player 5; it leaves the world; the world no longer holds an inventory for 1, the player 5 has no character, and the next character that the world gives is not 1.

## WorldPlayerJoinAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `WorldPlayerJoinCommand{PlayerID, Name}`
- Fields: `PlayerID`, `Name`
- Config (sample content, R2): `world.join.max_health`, `world.join.attack`, `world.join.defense`, `world.join.skills` and the numbers of each skill, `world.join.skill.<name>.<number>` ([skill](../skill.md)), `world.join.speed_per_second`, `world.join.radius`, `world.join.sight_units` (how far the character sees, in units: [sight](../sight.md))
- Steps:
  1. Nothing happens when the world knows no zone: there is nowhere to enter.
  2. `JoinPlayer`: the player gets the next character ID (one above the last given, never given twice), kept with its name, and is told (`PlayerJoined`). A player that has a character already gets that one, and is told again: so a player is never in the world twice.
  3. A new character, with the player as its `PlayerID` and the values of the config, is sent to the first zone in a [`ZoneCharacterEnterAction`](zone.md#zonecharacterenteraction). If the message cannot be delivered the world forgets the character again ([`WorldCharacterForgetAction`](#worldcharacterforgetaction)).
- Example: the player 5 joins as "An": the world gives the character 1 and tells the player 5; the first zone puts the character in a zonelayer. The player joins again: told again that it plays 1, and nothing else happens.

## WorldZoneAddAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldZoneAddCommand{Tiles, Statics, TickMs}`
- Fields: `Tiles` (the map; copied with `Clone`), `Statics` (the static entities that each zonelayer of the zone starts with), `TickMs` (the length of a tick of the zone)
- Steps:
  1. `RequestCreateEngine` with the tag `TagZone` and a zone state of this world (`Context.Self`) on the map. The world lists the zone when the cluster answers, not here (R12): `State.HandleDirective` takes the answer.
- Example: tick 1 the command; the cluster makes the zone and answers; at tick 2 the world lists it.

## WorldZoneLayerAddAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `WorldZoneLayerAddCommand{ZoneID, Capacity, RegenEvery, TickMs}`
- Fields: `ZoneID`, `Capacity`, `RegenEvery` (0: never heals), `TickMs` (the tick of the zonelayer)
- Steps:
  1. `RequestCreateEngine` with the tag `TagZoneLayer`, an empty zonelayer state of the zone and this world, and the actions it runs once at its first tick: [`ZoneLayerAnnounceToZoneAction`](zonelayer.md#zonelayerannouncetozoneaction), when `RegenEvery` is more than 0, [`ZoneLayerCharacterRegenAction`](zonelayer.md#zonelayercharacterregenaction), which heals at once and sets itself again every `RegenEvery` ticks. The spawners of the zone come to the zonelayer from the zone ([`ZoneZoneLayerAddAction`](zone.md#zonezonelayeraddaction)). The world lists the zonelayer when the cluster answers.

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

