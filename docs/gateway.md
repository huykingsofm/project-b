# Gateway

`server/gateway`, with the login in `server/service/auth`. The network face of the server: it takes a WebSocket from a client, logs it in, gives the game the commands it sends, and writes what the delivery gives its connection as frames. It knows nothing of the game: a command or an event is bytes. Design and reasons: [decisions](../plan/en/decisions.md#how-events-reach-clients), [protocol](../plan/en/protocol.md); the frames: [protocol](protocol.md); the hub that gives them: [delivery](delivery.md); the program that wires it all: [server](server.md).

## Entry points

| Call | What it does |
|---|---|
| `gateway.New(config, hub, accounts, world)` | makes a `Server`; the hub is a `gateway.Hub` (a `*delivery.Hub` is one), the accounts are `*auth.Service`, the world is a `gateway.World` |
| `server.ServeHTTP(w, r)` | makes a WebSocket of the request (the library is `gws`) and serves it until it ends; mount it at a path of the server |
| `server.Run(ctx)` | closes the connections that are silent, and when the context ends closes every connection with `CloseStopping` |
| `auth.New(store, auth.Options{AllowTemporary})` | the accounts ([accounts](../plan/en/accounts.md)); the store is an `auth.Store`: `authsqlite.Open(path)` on the server, `authmemory.New()` in the tests; `authtest.TestStore` is the contract that both keep |
| `service.LoginTemporary(name)` | a new temporary account; `ErrTemporaryClosed` when `AllowTemporary` is false, `ErrBadName` for a name that is empty, over `MaxNameLength` characters or has a control character |
| `service.LoginGuest(token)` | the guest account of the token, made for a token that no account has; `ErrBadToken` for a token that is not 32 bytes in base64url (`TokenLength` characters, no padding); the store keeps its SHA-256 only |
| `service.ForgetTemporary(player)`, `service.ForgetEveryTemporary()` | delete a temporary account (the gateway, when its connection closes) or all of them (the server, at the start) |
| `service.LinkCharacter(player, character)`, `service.CharacterOf(player)` | the character that an account plays; the first link stays |

## What the game gives (`gateway.World`)

| Method | Called |
|---|---|
| `ClaimsOf(player) []ClaimKey` | once for a connection, when it has logged in: the claims it takes with `hub.Takeover`, so a connection of a player that is held by an older one closes it (4006) and the game is told nothing of the claims taken |
| `Command(claims, message) RefusalCode` | for each command that is within the limits: the bytes of a `game.v1.ClientMessage` and the claims of the connection; 0 takes it, and any other code is sent to the client as a `Refusal` with the `seq` of the command (the codes from `RefusalGameFrom` are the game's) |

## A connection

| Step | What happens |
|---|---|
| 1 | a socket opens; the client has `HelloTimeout` to say `Hello`, or it is closed with 4000 |
| 2 | `Hello`: another version is 4001; credentials that `auth` refuses are 4002 (`temporary{name}`, or `guest{token}`); a good one makes the connection of the hub, takes its claims and answers `Welcome` (the version, `TickPeriod`, `has_character` from `CharacterOf`, the limits, and `Config`: the public variables of the configuration, from `gateway.Config.PublicConfig`, each by name as the text of its JSON value) |
| 3 | a frame that is not valid, too large, or comes before `Hello`, or a second `Hello`, is 4000 |
| 4 | `Ping` is answered with `Pong`; `StateRequest` goes to `hub.RequestState`; a `GameCommand` is counted in the window of a tick: over `MaxCommandsPerTick` it is refused (`RefusalTooFast`, with its `seq`), and a client that is over the limit in 5 windows in a row is closed with 4004 |
| 5 | a goroutine of the session reads what the hub gives the connection and writes each frame with `WriteAsync` (`frames.AppendServerFrame`); more than `MaxPendingFrames` frames waiting to be written is 4003 |
| 6 | the clock of a sync: `SubscribedFrame` starts it for an engine and `StateReadyFrame`, `StateRefusedFrame` or `UnsubscribedFrame` stops it; `SyncTimeout` is 4007 |
| 7 | when the connection of a temporary account closes, the hub releases its claims and the gateway deletes the account (`ForgetTemporary`) |
| 7 | a connection that sends nothing for two `HeartbeatPeriod` is closed with 4008 |
| 8 | the close of a connection that the hub closed has the code of its reason: `ErrQueueFull` 4003, `ErrReplaced` 4006, `ErrHubStopped` 4005; a close frame that the client does not answer in `CloseGrace` is followed by the close of the socket |

## The game of the gateway (`server/adapters/gatewaygame`)

`gatewaygame.World` is the `gateway.World` of this game, and `gatewaygamecluster.CommandSender` gives its commands to the engines of a cluster (`SetCluster`, before it runs). The character of a command is the one that the directory says the player plays: it is never in the message.

| Message | Becomes |
|---|---|
| `CreateCharacter{name, group_id, look_id, start_zone}` | `WorldPlayerCharacterCreateCommand` to the world; refused with `HAS_CHARACTER` when the directory says the player plays a character; the name is trimmed, and is 1 to 24 characters with no control character |
| `JoinWorld{}` | `WorldPlayerJoinCommand` to the world, with the character that the directory says the player plays; with none, the link of the account to a character is deleted (`Accounts.UnlinkCharacter`: the world lost it) and it is refused with `NO_CHARACTER` |
| `MoveTo{points}` | `ZoneLayerCharacterMoveToCommand` to the zonelayer of the character; 1 to 512 points (`MaxMovePoints`), refused with `BAD_MOVE` otherwise |
| `CastSkill`, `PickUp`, `TakeExit` | `ZoneLayerCharacterSkillCastCommand` (the skill, and the character or the point it is cast on; the normal attack is the skill 1), `ZoneLayerCharacterItemPickupCommand`, `ZoneLayerCharacterExitToCommand` to the zonelayer |
| `Chat{scope, text}` | `ZoneLayerChatSendCommand` or `ZoneChatSendCommand`; the text is 1 to 200 bytes of UTF-8 |
| `DeleteItem`, `SplitItem`, `MoveItem` | `ZoneLayerCharacterItemDeleteCommand`, `ZoneLayerCharacterItemSplitCommand`, `ZoneLayerCharacterItemMoveCommand` to the zonelayer, with the `InventoryItemID` of the stack (and the count, the slot) |
| `EquipItem`, `UnequipItem` | `ZoneLayerCharacterItemEquipCommand` (the `InventoryItemID`), `ZoneLayerCharacterItemUnequipCommand` (the slot of the equipment) to the zonelayer |
| `LearnSkill`, `UnlearnSkill`, `MoveSkillSlot` | `ZoneLayerCharacterSkillLearnCommand`, `ZoneLayerCharacterSkillUnlearnCommand`, `ZoneLayerCharacterSkillSlotMoveCommand` to the zonelayer, with the `InventoryItemID` of the stack that teaches the skill (and the slot) |
| `Say` | `ZoneLayerCharacterSayCommand` to the zonelayer: the kind of line (`BubbleKind`) and the variant that the client picked |
| `Breakthrough` | `ZoneLayerCharacterBreakthroughCommand` to the zonelayer: the ids of the pill stacks put in |
| `SetSeclusion` | `ZoneLayerCharacterSeclusionSetCommand` to the zonelayer: `on` starts or ends the seclusion |
| `SpendPotential`, `ResetPotential` | `ZoneLayerCharacterPotentialSpendCommand` (the group by name and the points), `ZoneLayerCharacterPotentialResetCommand` to the zonelayer |
| `SetRun` | `ZoneLayerCharacterRunSetCommand` to the zonelayer, with the number of the message (`Seq`): Shift held (`run` true) or let go; the player is told in which tick it took effect (`CommandResolved`), so that the client works its moves out with the speed of the new gait from that tick |
| `UseItem`, `SetUsableItemSlot` | `ZoneLayerCharacterItemUseCommand` (the `InventoryItemID`), `ZoneLayerCharacterUsableItemSlotSetCommand` (the slot and the kind) to the zonelayer |

A command that is not taken is refused with a `game.v1.RefusalReason`: `BAD_MESSAGE` (bytes that are not a message, or one that says nothing), `BAD_NAME`, `BAD_MOVE`, `BAD_TEXT`, `NOT_IN_WORLD` (the player has no character standing in a zonelayer), `BUSY` (the engine has no room), `HAS_CHARACTER`, `NO_CHARACTER`, `BAD_LOOK` (the `look_id` of `CreateCharacter` is not one of the looks of the world, from 1 to `Config.LookCount`; the world makes no character with one either), `BAD_START_ZONE` (the `start_zone` of `CreateCharacter` is not one of `Config.StartZones`, which is `player.start_zones`; nor does the world make one). The client makes a character only when the account has none (`Welcome.has_character`), and sends `JoinWorld` once it is told the character: the directory learns of it before the client does (the hub applies an event before it sends it on), so the `JoinWorld` finds it. `gatewaygame.New` takes the directory, the sender of the commands, the accounts (`Accounts`, the `auth.Service`) and the limits.

## Tests

`gatewaytest` runs a gateway of any hub and world on a server of `httptest` (`Serve`) and has a `Client` that follows the protocol (it keeps the frames of the server, and can stop reading). `gatewaytest/toygateway` is that gateway on the toy game of the delivery, with the accounts in memory and a `World` that records the commands and refuses as it is told: it cannot be in a program with the real game, whose state types have other names. The tests of `gatewaygame` dial the real thing: the engines of the test world, the hub, the game of the delivery with the encoder of the protocol, the gateway and the accounts: a player makes its character and joins, walks, is seen by another, chats, is refused (also a second `CreateCharacter` and a `JoinWorld` with no character), an account whose character the world lost is unlinked and makes another, and a player is taken out of the world when its connection closes.

- Benchmarks: [gateway](benchmark/gateway.md).
