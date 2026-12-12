# Actions

An action is one step of the plan of an engine. Each belongs to exactly one scope of this game (the state it changes) and is a `sim.Action[S]` for the state type `S` of that scope: [world](world.md), [zone](zone.md), [zonelayer](zonelayer.md) or [hidden](hidden.md). Code: [`server/game/sim/action`](../../server/game/sim/action); what an action is made of is in [`platform/sim`](../../platform/sim). Entities: [docs/entity](../entity/entity.md). Rules: [R11](../../plan/rule/r11-action-naming-and-files.md) (names).

## Naming

| Thing | Form |
|---|---|
| Type | `<Scope><Words>Action`, words from general to specific |
| File | `<scope>_<words>_action.go` |
| ID | `<Type>ID`, a constant of type `sim.ActionID` in the register `id.go` |

## Keys of an entry

Each action lists these keys, in this order, and leaves out the ones that do not apply.

| Key | Meaning |
|---|---|
| Kind | intent (from a command), message (from another engine), system (heal over time), made (added by another action); cancellable, standing |
| Priority | when it runs in the tick |
| Command | the command that makes it |
| Fields | what it carries |
| Reads | what it needs from elsewhere |
| Config | the config variables it uses |
| When busy | what it does while a skill is not ready |
| Schedule | when a system action runs |
| Standing | how it stays in the plan |
| Sent by | the actions that send it, and what a failed delivery means |
| Created by | the action that adds it to the plan |
| On failure | what a failed delivery of a message it sends means |
| On cancel | what it settles when cancelled |
| Steps | numbered, in order |
| Example | numbers and ticks |

## Priorities

A smaller number runs first; equal priorities run in the order they arrived.

| Name | Value |
|---|---|
| `PrioritySystem` | -200 |
| `PriorityOrder` | -150 |
| `PriorityIntent` | -100 |
| `PriorityModifier` | -50 |
| `PriorityResolve` | 0 |

## Registry

What must happen outside a state goes in its `sim.ActionRegistry[S]` and happens after the plan.

| Call | Target |
|---|---|
| `Send[T](to, onFail, actions...)` | a message to the state with the ID `to`, whose actions are `sim.Action[T]` |
| `Get[T](id)` | the latest state that the engine with the ID published, as a `T` (see [Reading other states](#reading-other-states)) |
| `ToSelf` | this action again, next tick |
| `ToSelfAt` | this action again, at a tick (a tick that is not in the future is the next one) |
| `RequestCreateEngine(tag, state, startActions...)` | asks the cluster for an engine of a state without an ID, which runs the actions given once at its first tick; the state that is to list it takes the answer (`sim.DirectiveHandler`), not the action ([engines](../engine_lifecycle.md)) |
| `RequestRetireEngine(id, tag)` | asks the cluster to retire the engine |

## Failed delivery

Every message carries an `OnFail`: data, not a function, so the message can be written whole.

| Type (package `onfail`) | ID | What it does | Holds |
|---|---|---|---|
| `onfail.Retry{}` | 1 | sends the message again to the same address | nothing |
| `onfail.Redirect{To}` | 2 | sends it again to `To`, another engine | a state ID |
| `onfail.Compensate{With}` | 3 | sends `With`, the message that undoes what the first set going | a message: where it goes, its actions, its own `OnFail` |
| `onfail.Escalate{To}` | 4 | gives the message to `To` to decide | a state ID |
| `onfail.Drop{}` | 5 | forgets the message | nothing |

| Package | Holds |
|---|---|
| `platform/sim` | `Header`, `DeliveryFailure`, the interfaces `Message`, `OnFail` and `Bouncer`, the message that carries actions (`ActionMessage[S]`, made with `NewActionMessage` or `Registry.Send`) and the codecs |
| `platform/sim/onfail` | the kinds above, each in a file of its own (`retry.go`, `redirect.go`, `compensate.go`, `notify.go`, `escalate.go`, `drop.go`), the register of their IDs, and `onfail.Register(codecs)` |
| `server/game/sim/action` | the actions, and `action.Register(codecs)` |

- `sim.OnFail` is an interface: `ID()`, `Handle(Bouncer, Message, DeliveryFailure)`, `Encode(w)`, `Clone()` (a kind that holds only values returns itself). A kind runs itself on the engine that sent the message through `sim.Bouncer`.
- `onfail.Retry`, `onfail.Redirect` and `onfail.Escalate` drop the message when it was tried `bounce.max_attempts` times, and every kind that sends again drops it while the engine stops.
- `onfail.Retry` also drops the message, at once, when the engine it is for was retired (`DeliveryFailureRetired`): sending it again fails the same way, so its `OnFail` is asked once and not after every attempt.

### Why a message could not be delivered

| `sim.DeliveryFailure` | Number | Meaning |
|---|---|---|
| `DeliveryFailureRetired` | 1 | the state was retired |
| `DeliveryFailureNotStarted` | 2 | the engine does not exist yet, or the ID names none; the message can be sent again |
| `DeliveryFailureStopping` | 3 | the engine, or the cluster, is stopping |

- The router says `DeliveryFailureRetired` for an engine that was retired, and `DeliveryFailureNotStarted` for any other ID with no engine: it does not know which of those IDs are given.
- A message with no `OnFail` is dropped, and logged.

### What ends an action that repeats

| Question | Answer |
|---|---|
| Who ends an action that sets itself again? | the action: when its actor is no longer in the state it does nothing and does not set itself again |
| What stops an action in the plan of this tick from running? | `Plan.Cancel`, which takes effect at once |

## Reading other states

- No state keeps a copy of another's data; an action reads the latest state that the engine with an ID published, with `Registry.Get[T](id)`, which may be a few ticks old or missing.
- `T` is the Go type of the state or an interface of its read methods (`ReadOnlyZoneState`, `ReadOnlyZoneLayerState`), so an action cannot change a state that is not its own. It returns `sim.ErrStateNotFound` when nothing was published and `sim.ErrStateWrongType` when the state is not a `T`.
- A state keeps the IDs of the states it needs to read: a zonelayer its zone and its world, a zone its world (and its exits the zones they lead to), the world every zone and zonelayer. What an action does when a read fails is stated in its own entry.

| Read | From |
|---|---|
| map | `Get[zonestate.ReadOnlyZoneState](zoneID)`, then `TileMap()` |
| exits | the same, then `ExitEntityByID` |
| zonelayers and capacity of a zone | the same, then `ZoneLayerSlots()` |
| characters held by a zonelayer | `Get[zonelayerstate.ReadOnlyZoneLayerState](id)`, then `CharacterCount()` |
| every zone and zonelayer | `Get[worldstate.ReadOnlyWorldState](worldID)`, then `ZoneIDs()`, `ZoneLayerIDs()` |
| the hidden engine | the same, then `HiddenID()` (0: none yet) |
| the zone of a zonelayer | `Get[zonelayerstate.ReadOnlyZoneLayerState](id)`, then `ZoneID()` |

## Cooldowns

- A cooldown is part of the skill that has it: the tick at which the skill is ready again ([skill](../skill.md)).
- A tick means nothing in another zonelayer, whose ticks are others and of another length: a character that takes an exit carries when each skill is ready, and when each modifier ends, as the milliseconds left (`Character.Leave`), and the zonelayer it enters turns them into its own ticks, rounded up (`Character.Arrive`), so nothing ends early ([character](../entity/character.md#equipment-and-modifiers)).
- A character that is hidden carries them the same way, and the real time that passed while it was hidden is taken off them when it is shown (`Character.Elapse`, [hidden](hidden.md#hiddencharactershowaction)): its cooldowns and its modifiers run on in real time.

## Index

| Scope | Action | Kind |
|---|---|---|
| world | [WorldCharacterCreateAction](world.md#worldcharactercreateaction) | message |
| world | [WorldCharacterForgetAction](world.md#worldcharacterforgetaction) | message |
| world | [WorldChatPrivateSendAction](world.md#worldchatprivatesendaction) | intent |
| world | [WorldClockSyncAction](world.md#worldclocksyncaction) | system |
| world | [WorldHiddenAddAction](world.md#worldhiddenaddaction) | intent |
| world | [WorldPlayerCharacterCreateAction](world.md#worldplayercharactercreateaction) | intent |
| world | [WorldPlayerJoinAction](world.md#worldplayerjoinaction) | intent |
| world | [WorldZoneAddAction](world.md#worldzoneaddaction) | intent |
| world | [WorldZoneExitAddAction](world.md#worldzoneexitaddaction) | intent |
| world | [WorldZoneSpawnerAddAction](world.md#worldzonespawneraddaction) | intent |
| zone | [ZoneCharacterEnterAction](zone.md#zonecharacterenteraction) | intent |
| zone | [ZoneChatSendAction](zone.md#zonechatsendaction) | intent |
| zone | [ZoneClockSyncAction](zone.md#zoneclocksyncaction) | system |
| zone | [ZoneZoneLayerCreateAction](zone.md#zonezonelayercreateaction) | intent |
| zone | [ZoneSpawnersSendAction](zone.md#zonespawnerssendaction) | message |
| zone | [ZoneExitAddAction](zone.md#zoneexitaddaction) | message |
| zone | [ZoneSpawnerAddAction](zone.md#zonespawneraddaction) | message |
| zonelayer | [ZoneLayerCharacterMoveToReplaceAction](zonelayer.md#zonelayercharactermovetoreplaceaction) | order |
| zonelayer | [ZoneLayerCharacterMoveToAction](zonelayer.md#zonelayercharactermovetoaction) | intent |
| zonelayer | [ZoneLayerCharacterAutoModeSetAction](zonelayer.md#zonelayercharacterautomodesetaction) | intent |
| zonelayer | [ZoneLayerCharacterSkillCastAction](zonelayer.md#zonelayercharacterskillcastaction) | intent |
| zonelayer | [ZoneLayerCharacterNormalAttackTriggerAction](zonelayer.md#zonelayercharacternormalattacktriggeraction) | made |
| zonelayer | [ZoneLayerCharacterDamageAction](zonelayer.md#zonelayercharacterdamageaction) | made |
| zonelayer | [ZoneLayerCharacterHitTakenAction](zonelayer.md#zonelayercharacterhittakenaction) | made |
| zonelayer | [ZoneLayerCharacterRunSetAction](zonelayer.md#zonelayercharacterrunsetaction) | made |
| zone | [ZoneSpiritualQiShareAction](zone.md#zonespiritualqishareaction) | system |
| zone | [ZoneSpiritualQiDemandRecordAction](zone.md#zonespiritualqidemandrecordaction) | message |
| zonelayer | [ZoneLayerSpiritualQiDemandSendAction](zonelayer.md#zonelayerspiritualqidemandsendaction) | system |
| zonelayer | [ZoneLayerSpiritualQiGrantShareAction](zonelayer.md#zonelayerspiritualqigrantshareaction) | message |
| zonelayer | [ZoneLayerCharacterKillRewardGrantAction](zonelayer.md#zonelayercharacterkillrewardgrantaction) | made |
| zonelayer | [ZoneLayerCharacterSeclusionSetAction](zonelayer.md#zonelayercharacterseclusionsetaction) | intent |
| zonelayer | [ZoneLayerCharacterPotentialSpendAction](zonelayer.md#zonelayercharacterpotentialspendaction) | intent |
| zonelayer | [ZoneLayerCharacterPotentialResetAction](zonelayer.md#zonelayercharacterpotentialresetaction) | intent |
| zonelayer | [ZoneLayerCharacterDragonFlightTriggerAction](zonelayer.md#zonelayercharacterdragonflighttriggeraction) | made |
| zonelayer | [ZoneLayerCharacterDragonFlightChargeExpireAction](zonelayer.md#zonelayercharacterdragonflightchargeexpireaction) | made |
| zonelayer | [ZoneLayerSkillEntityDragonFlightMoveAction](zonelayer.md#zonelayerskillentitydragonflightmoveaction) | made, standing |
| zonelayer | [ZoneLayerCharacterShieldGrantAction](zonelayer.md#zonelayercharactershieldgrantaction) | intent, standing |
| zonelayer | [ZoneLayerCharacterRegenAction](zonelayer.md#zonelayercharacterregenaction) | system |
| zonelayer | [ZoneLayerCharacterEnterAction](zonelayer.md#zonelayercharacterenteraction) | message |
| zonelayer | [ZoneLayerCharacterExitToAction](zonelayer.md#zonelayercharacterexittoaction) | intent |
| zonelayer | [ZoneLayerCharacterHideAction](zonelayer.md#zonelayercharacterhideaction) | intent |
| zonelayer | [ZoneLayerCharacterItemPickupAction](zonelayer.md#zonelayercharacteritempickupaction) | intent |
| zonelayer | [ZoneLayerItemEntityAddAction](zonelayer.md#zonelayeritementityaddaction) | message |
| zonelayer | [ZoneLayerItemEntityRemoveAction](zonelayer.md#zonelayeritementityremoveaction) | made |
| zonelayer | [ZoneLayerCharacterItemDeleteAction](zonelayer.md#zonelayercharacteritemdeleteaction) | intent |
| zonelayer | [ZoneLayerCharacterItemSplitAction](zonelayer.md#zonelayercharacteritemsplitaction) | intent |
| zonelayer | [ZoneLayerCharacterItemMoveAction](zonelayer.md#zonelayercharacteritemmoveaction) | intent |
| zonelayer | [ZoneLayerCharacterItemEquipAction](zonelayer.md#zonelayercharacteritemequipaction) | intent |
| zonelayer | [ZoneLayerCharacterItemUnequipAction](zonelayer.md#zonelayercharacteritemunequipaction) | intent |
| zonelayer | [ZoneLayerCharacterModifierExpireAction](zonelayer.md#zonelayercharactermodifierexpireaction) | system |
| zonelayer | [ZoneLayerCharacterSkillLearnAction](zonelayer.md#zonelayercharacterskilllearnaction) | intent |
| zonelayer | [ZoneLayerCharacterSkillUnlearnAction](zonelayer.md#zonelayercharacterskillunlearnaction) | intent |
| zonelayer | [ZoneLayerCharacterSkillSlotMoveAction](zonelayer.md#zonelayercharacterskillslotmoveaction) | intent |
| zonelayer | [ZoneLayerCharacterUsableItemSlotSetAction](zonelayer.md#zonelayercharacterusableitemslotsetaction) | intent |
| zonelayer | [ZoneLayerCharacterItemUseAction](zonelayer.md#zonelayercharacteritemuseaction) | intent |
| zonelayer | [ZoneLayerCharacterCorpseLayAction](zonelayer.md#zonelayercharactercorpselayaction) | made |
| zonelayer | [ZoneLayerCharacterLootDropAction](zonelayer.md#zonelayercharacterlootdropaction) | made |
| zonelayer | [ZoneLayerChatSendAction](zonelayer.md#zonelayerchatsendaction) | intent, message |
| zonelayer | [ZoneLayerClockSyncAction](zonelayer.md#zonelayerclocksyncaction) | system |
| zonelayer | [ZoneLayerSpawnersRequestAction](zonelayer.md#zonelayerspawnersrequestaction) | system |
| zonelayer | [ZoneLayerTownsfolkWalkAction](zonelayer.md#zonelayertownsfolkwalkaction) | intent |
| hidden | [HiddenCharacterAddAction](hidden.md#hiddencharacteraddaction) | message |
| hidden | [HiddenCharacterRemoveAction](hidden.md#hiddencharacterremoveaction) | intent |
| hidden | [HiddenCharacterShowAction](hidden.md#hiddencharactershowaction) | intent |
| hidden | [HiddenClockSyncAction](hidden.md#hiddenclocksyncaction) | system |
