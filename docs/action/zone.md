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
  1. `SendMessage`: last 100 kept; the events get it with the real time of its tick (`UnixMsAt`, from the clock of the zone; 0 when it has none).
  2. For each zonelayer, sends [`ZoneLayerChatSendAction`](zonelayer.md#zonelayerchatsendaction) with the same character and text; dropped if not delivered.
- Example: tick 5 "hello zone"; recorded at tick 5; zonelayers 1 and 2 have it at tick 6.

## ZoneClockSyncAction

- Kind: system
- Priority: `PrioritySystem`
- Command: `ZoneClockSyncCommand{UnixMs}`, sent by what is outside the game (`clockgamecluster.ClockSyncer`, [server](../server.md#the-real-time))
- Fields: `UnixMs` (the real time now, in milliseconds since 1970)
- Steps:
  1. `SyncClock`: the clock of the zone is the time sent at the tick the action runs in (`state.Clock{UnixMs, Tick}`). The real time of any tick is worked out from it, in the ticks of the zone (`UnixMsAt`): what a client is told of a time (R9).
- Example: ticks of 50 ms, the time 1,800,000,000,000 at tick 100: a message sent at tick 120 is told as sent at 1,800,000,001,000.

## ZoneZoneLayerCreateAction

- Kind: intent
- Priority: `PriorityResolve`
- Command: `ZoneZoneLayerCreateCommand{Capacity, RegenEvery}`
- Fields: `Capacity` (the characters the zonelayer holds), `RegenEvery` (in ticks of the zone; 0: never heals)
- Steps:
  1. `RequestCreateEngine` with the tag `zone.ZoneLayerTag(Capacity)`, an empty zonelayer state of this zone and its world that ticks as the zone does and has the clock of the zone (the real time of this tick, at the tick 0 of the zonelayer), and the actions it runs once at its first tick: [`ZoneLayerPopulateAction`](zonelayer.md#zonelayerpopulateaction), [`ZoneLayerSpawnersRequestAction`](zonelayer.md#zonelayerspawnersrequestaction) and, when `RegenEvery` is more than 0, [`ZoneLayerCharacterRegenAction`](zonelayer.md#zonelayercharacterregenaction), which heals at once and sets itself again every `RegenEvery` ticks.
- Note: the zone lists the zonelayer when the cluster answers (`HandleDirective`: the ID of the engine and the room that the tag says); an answer that says the engine was not made lists nothing.

## ZoneSpawnersSendAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `ZoneLayerID`
- Sent by: [`ZoneLayerSpawnersRequestAction`](zonelayer.md#zonelayerspawnersrequestaction); `onfail.Retry`
- Steps:
  1. When the zone does not list the zonelayer yet, `ToSelf` for the next tick.
  2. Else sends [`ZoneLayerSpawnerAddAction`](zonelayer.md#zonelayerspawneraddaction) with each spawner of the zone to the zonelayer; `onfail.Retry`.
- Note: a spawner that the zone gets after it lists the zonelayer is sent by [`ZoneSpawnerAddAction`](#zonespawneraddaction); one that is sent twice is counted once by the zonelayer.

## ZoneSpawnerAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `Spec`, `Template`, `Group`
- Sent by: [`WorldZoneSpawnerAddAction`](world.md#worldzonespawneraddaction); `onfail.Retry`
- Steps:
  1. `AddSpawner`: the zone keeps the spawner as an entity ([spawner](../entity/spawner.md)) with the next number it counts.
  2. For each zonelayer it has, sends [`ZoneLayerSpawnerAddAction`](zonelayer.md#zonelayerspawneraddaction) with the spawner; `onfail.Retry`.
- Note: a zonelayer that the zone lists later asks for the spawners that the zone has ([`ZoneSpawnersSendAction`](#zonespawnerssendaction)); a zonelayer that is sent one twice counts it once.

## ZoneExitAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `Area`, `ToZoneID`, `Arrival`
- Sent by: [`WorldZoneExitAddAction`](world.md#worldzoneexitaddaction); dropped if not delivered
- Steps:
  1. `AddExit`: an area that is empty or not in the map of the zone, or a target that is not a zone, adds nothing; otherwise the zone has an exit entity with the next number, and the events get `ExitAdded`.

### ZoneSpiritualQiShareAction

Every `zone.spiritual_qi.period_milliseconds`, makes the qi of the zone (`spiritualQi` of the world file: `perSecond` and `capacity`) and answers the demands that its zonelayers recorded: each gets its demand when the pool holds enough, and else its part of what the pool holds, in proportion to its demand, as a `ZoneLayerSpiritualQiGrantShareAction`.

### ZoneSpiritualQiDemandRecordAction

The demand of a zonelayer, in qi units, that the zone keeps until it shares.
