# Hidden actions

State: [`state/hidden`](../../server/game/sim/state/hidden): the characters that a player plays and that no connection holds, each as `HiddenCharacter{Character, From{ZoneLayerID, Position}, HiddenAtUnixMilliseconds}`. A hidden character stands nowhere and does nothing: its times are the milliseconds left (`Character.Leave`), and the real time that passes while it is hidden is taken off them when it is shown (`Character.Elapse`, [character](../entity/character.md#equipment-and-modifiers)). The world asks for the one hidden engine when it is made ([`WorldHiddenAddAction`](world.md#worldhiddenaddaction)); it ticks every `hidden.tick_milliseconds`. Its events (`CharacterHidden`, `CharacterShown`, `CharacterRemoved`, with the character and its player) have no audience: no client is told, and the game of the delivery follows them ([delivery](../delivery.md)). Registry: `sim.ActionRegistry[*hiddenstate.State]`. Conventions, keys and priorities: [index](index.md). The design: [accounts](../../plan/en/accounts.md).

## HiddenCharacterAddAction

- Kind: message
- Priority: `PrioritySystem`: it runs before anything else of its tick, so that a show or a removal of a character that arrives in the same tick finds it (the engine ticks slowly, and the messages often wait for the same tick)
- Fields: `Hidden` (the character, where it stood, and the real time it was hidden at)
- Sent by: [`ZoneLayerCharacterHideAction`](zonelayer.md#zonelayercharacterhideaction), with `onfail.Compensate` that puts it back where it stood; by [`WorldPlayerCharacterCreateAction`](world.md#worldplayercharactercreateaction), with a new character that stood in no zonelayer (`From` is empty), with `onfail.Compensate` that makes the world forget it; and by [`HiddenCharacterShowAction`](#hiddencharactershowaction), as the compensation that hides it again
- Steps:
  1. `HideCharacter`: the engine keeps a copy of the character and says so (`CharacterHidden`). A character that it holds already is not changed, and nothing is said.
- Example: the guest 1 is hidden from the zonelayer 3 at (200, 160) at 1,800,000,000,000: the hidden engine holds it, and the game of the delivery knows that it is hidden.

## HiddenCharacterRemoveAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `HiddenCharacterRemoveCommand{CharacterID}`, sent by the game of the delivery for the character of a temporary account (or of a player with no account) that never joined, when its connection is gone or the server starts
- Fields: `CharacterID`
- Steps:
  1. Nothing for a character that the engine does not hold.
  2. `RemoveCharacter`: the engine lets the character go for good and says so (`CharacterRemoved`).
  3. Sends [`WorldCharacterForgetAction`](world.md#worldcharacterforgetaction) to the world; dropped if not delivered.
- Example: a temporary account makes the character 4, and its tab is closed before it joins: the character leaves the hidden engine, and the world forgets that the player plays it.

## HiddenCharacterShowAction

- Kind: intent
- Priority: `PriorityIntent`
- Sent by: [`WorldPlayerJoinAction`](world.md#worldplayerjoinaction), with `onfail.Retry`
- Command: `HiddenCharacterShowCommand{CharacterID}`, sent by the game of the delivery for a character whose hiding it asked for and that is hidden while a connection holds its player again (the `JoinWorld` of that player found it still in its zonelayer)
- Fields: `CharacterID`
- Reads: the published world (its first zone; `ToSelf` for the next tick while it has published nothing), the published zonelayer `From` and its zone (whether the zonelayer is still there and how many it holds)
- Steps:
  1. Nothing for a character that the engine does not hold.
  2. `ShowCharacter`: the engine lets the character go and says so (`CharacterShown`).
  3. `Elapse`: the real time of this tick, by the clock of the hidden engine, less `HiddenAtUnixMilliseconds`, is taken off its times. Nothing is taken when either is 0 (a clock never set).
  4. When the zonelayer `From` published a copy, its zone lists it, and it holds fewer characters than its capacity, sends [`ZoneLayerCharacterEnterAction`](zonelayer.md#zonelayercharacterenteraction) to it, at `From.Position`. Otherwise sends [`ZoneCharacterEnterAction`](zone.md#zonecharacterenteraction) to the first zone of the world, which puts it at the spawn. Either message has `onfail.Compensate` with a `HiddenCharacterAddAction` that hides it again, from now.
- Example: the guest 1 used its attack of 10 s cooldown and its buff of 3 s was on; it is hidden at 1,000,000 and shown when the clock says 1,004,000: it enters its zonelayer at its place with 6 s of cooldown left, and the buff, which ended, keeps 1 ms and ends at the first tick of the zonelayer, told as `CharacterModifierRemoved{Reason: expired}`. When the zonelayer is full, or was retired, the character enters the first zone at its spawn, as a new character does (it stood in no zonelayer).

## HiddenClockSyncAction

- Kind: system
- Priority: `PrioritySystem`
- Command: `HiddenClockSyncCommand{UnixMs}`, sent by what is outside the game (`clockgamecluster.ClockSyncer`, [server](../server.md#the-real-time))
- Fields: `UnixMs` (the real time now, in milliseconds since 1970)
- Steps:
  1. `SyncClock`: the clock of the hidden engine is the time sent at the tick the action runs in (`state.Clock{UnixMs, Tick}`). The real time of a tick is worked out from it (`UnixMsAt`), which is how long a character was hidden.
