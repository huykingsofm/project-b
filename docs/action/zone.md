# Zone actions

State: [`state/zone`](../../server/game/sim/state/zone): the map, the exit entities, the zonelayers and their capacity, messages said in the zone. The zone keeps no count of who is in its zonelayers. Registry: `sim.ActionRegistry[*zonestate.State]`. Conventions, keys and priorities: [index](index.md).

Crossing to another zone is not a zone action: see [`ZoneLayerCharacterExitToAction`](zonelayer.md#zonelayercharacterexittoaction).

## ZoneCharacterEnterAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneCharacterEnterCommand{Character}` (the whole character, made or loaded outside the core)
- Fields: `Character`
- Reads: published state of each zonelayer of the zone, for its count (a zonelayer that published nothing counts as empty); not waited for
- Steps:
  1. Picks the first zonelayer, in the zone's order, that holds fewer characters than its capacity; nothing if none.
  2. Sends [`ZoneLayerCharacterEnterAction`](zonelayer.md#zonelayercharacterenteraction) with an arrival position that is not a tile (so the map's spawn is used); dropped if not delivered.
- Example: two zonelayers of capacity 2; the first two characters go to zonelayer 1; once it has published two, the third goes to zonelayer 2.

## ZoneChatSendAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `ZoneChatSendCommand{FromID, Text}`
- Fields: `FromID`, `Text`
- Steps:
  1. `SendMessage`: last 100 kept; the events get it.
  2. For each zonelayer, sends [`ZoneLayerChatSendAction`](zonelayer.md#zonelayerchatsendaction) with the same character and text; dropped if not delivered.
- Example: tick 5 "hello zone"; recorded at tick 5; zonelayers 1 and 2 have it at tick 6.

## ZoneZoneLayerAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `ZoneLayerID`, `Capacity`
- Sent by: [`ZoneLayerAnnounceToZoneAction`](zonelayer.md#zonelayerannouncetozoneaction); dropped if not delivered
- Steps:
  1. `AddZoneLayer`: the zone knows the zonelayer, with room for `Capacity` characters.
  2. For each spawner it has, sends [`ZoneLayerSpawnerAddAction`](zonelayer.md#zonelayerspawneraddaction) to the zonelayer; `onfail.Retry`.

## ZoneSpawnerAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `Spec`, `Template`, `Group`
- Sent by: [`WorldZoneSpawnerAddAction`](world.md#worldzonespawneraddaction); `onfail.Retry`
- Steps:
  1. `AddSpawner`: the zone keeps the spawner as an entity ([spawner](../entity/spawner.md)) with the next number it counts.
  2. For each zonelayer it has, sends [`ZoneLayerSpawnerAddAction`](zonelayer.md#zonelayerspawneraddaction) with the spawner; `onfail.Retry`.
- Note: a zonelayer that the zone learns of later gets the spawners that the zone has, from [`ZoneZoneLayerAddAction`](#zonezonelayeraddaction); a zonelayer that is sent one twice counts it once.

## ZoneExitAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `Area`, `ToZoneID`, `Arrival`
- Sent by: [`WorldZoneExitAddAction`](world.md#worldzoneexitaddaction); dropped if not delivered
- Steps:
  1. `AddExit`: an area that is empty or not in the map of the zone, or a target that is not a zone, adds nothing; otherwise the zone has an exit entity with the next number, and the events get `ExitAdded`.

