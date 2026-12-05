# Accounts

Status: `agreed` (approved by the owner on 2026-12-05). Steps 2 and 3 are built: the flags `-environment` and `-accounts-database`, `LoginTemporary` and `LoginGuest`, the store `authsqlite`, `Welcome.has_character`; the hidden engine with its actions, `Character.Elapse`, the `ReleasedCharacterSender` that hides a guest and shows it again, the link of a character, `settleWhoWasPlayed`. The client logs in as a temporary account until step 4.

There are two kinds of account. A temporary account, for development only, is gone with its character when its connection closes. A guest account is kept. It has an ID and a token that its browser holds. When its connection closes, its character goes to the hidden engine and stops, with its time running on. When it logs in again, the character comes back to its zonelayer and its place.

## What there is today

| Where | What |
|---|---|
| `server/service/auth` | `LoginGuest(name)` makes a new player in memory (`authmemory`, the IDs counted again from 1 at each start) and a token, told in `Welcome`; `LoginToken(token)` finds the player again |
| the client | logs in as a guest every time; it never reads the token of `Welcome` |
| `deliverygame.GuestCharacterRemover` | when the claims of a connection are released, it sends `ZoneLayerCharactersRemoveCommand`: the character leaves the world for good (`WorldCharacterForgetAction`) |
| `cmd/game` at the start | `removeWhoWasPlayed` removes every character that has a player |
| `cmd/game` | flags only (`-dir`, `-world`, `-addr`, `-tick`, `-seed`), with no environment |

## The design

### 1. Two kinds of account

| Kind | Made by | Kept | When its connection closes |
|---|---|---|---|
| `temporary` | `Hello.temporary{name}`, only when the server runs with `-environment development` | no: its row is deleted at the close and at each start | the account and its character are removed (as today) |
| `guest` | `Hello.guest{token}`: a token that no account has makes one | yes | its character is hidden; a character that an account is linked to is never removed |

- `-environment` is `development` or `production` (the default). Outside development, `Hello.temporary` is refused with 4002.
- `-accounts-database` is the path of the database (default `<dir>/accounts.sqlite3`).
- The word "guest" means only the account that is kept.

### 2. The token of a guest

- The client makes it: 32 bytes from `crypto.getRandomValues`, written in base64url (43 characters).
- The client keeps it in a cookie: `Path=/; Max-Age=34560000; SameSite=Strict`, plus `Secure` on https.
- The client sends it in `Hello.guest`. It is the one authentication (`Welcome` no longer carries a token).
- The server keeps only its SHA-256 hash. A token that is not 43 characters of base64url is refused with 4002.

### 3. The store: sqlite3 behind a port

- `auth.Store` is the port, defined by `auth` (R1). Its methods:
  - `NewTemporaryAccount(name)`, `DeleteTemporaryAccount(id)`, `DeleteTemporaryAccounts()`
  - `FindOrMakeGuestAccount(hash)`: one hash is one guest, also when it is asked for twice at once
  - `LinkCharacter(player, character)`, `CharacterOf(player)`, `KindOf(player)`
- `server/adapters/authsqlite` uses `modernc.org/sqlite` (pure Go, no cgo). Its schema is embedded and moved on by `PRAGMA user_version`, with WAL and foreign keys on.
- `authmemory` stays as the store of the tests.
- Postgres takes its place only when there are many players, as another adapter of the same port.

```sql
CREATE TABLE accounts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  kind TEXT NOT NULL CHECK (kind IN ('guest', 'temporary')),
  name TEXT NOT NULL DEFAULT '',
  token_hash BLOB UNIQUE,
  created_at_unix_milliseconds INTEGER NOT NULL);
CREATE TABLE account_characters (
  account_id INTEGER PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
  character_id INTEGER NOT NULL UNIQUE);
```

- The `id` is the `PlayerID`. `AUTOINCREMENT` never gives an ID twice, and both kinds count from the same numbers.
- The character itself (its stats, items and place) stays in the states, kept by the checkpoints and the event log. The database holds only the account and the link from the account to its character.
- `account_characters` is written after the tick that made the character ends (R12). At the start, a missing link of a guest's character is written again.

### 4. The protocol (pre-alpha: changed as it is, R15)

- `transport.v1.Hello.credentials`: `Temporary temporary = 3 {name}` or `Guest guest = 4 {token}`. The old `token` credential is gone.
- `Welcome`: the `token` is gone, and `bool has_character` says whether the account has a character.
- `EnterWorld{name, group_id}` does not change: an account that has a character comes back to it, and the name and the group are not read.

### 5. The hidden engine

- It is game logic, not platform (`server/game/sim/state/hidden`). It holds the characters that have a player and no connection. Each is held as `HiddenCharacter{Character, From{ZoneLayerID, Position}, HiddenAtUnixMilliseconds}`.
- It does nothing at a tick, so it ticks at a wide period (`hidden.tick_milliseconds`, 1000 by default).
- The world asks for it when it starts (`WorldHiddenAddAction`, sent by the world file: `RequestCreateEngine`, the tag `TagHidden`) and keeps its ID (`HiddenID`), as it does for a zone.
- It is sent the real time like the other engines (`HiddenClockSyncAction`).
- The actions, each with a command of the same name (R11):

| Action | Engine | What it does |
|---|---|---|
| `ZoneLayerCharacterHideAction{CharacterID}` | zonelayer | takes the character out to move it (`RemoveCharacterEntityToMove`), turns its times into milliseconds (`Leave`), notes the real time (`Clock.UnixMsAt`), and sends `HiddenCharacterAddAction` with `onfail.Compensate` that puts it back; a dead character is healed whole and comes back at the spawn |
| `HiddenCharacterAddAction` | hidden | keeps the character and emits `CharacterHidden` |
| `HiddenCharacterShowAction{CharacterID}` | hidden | takes the character out and lets its time pass (`Elapse`); when the zonelayer `From` still exists and has room, sends `ZoneLayerCharacterEnterAction{At: From.Position}`; otherwise `ZoneCharacterEnterAction` to the first zone (its spawn); both with `onfail.Compensate` that hides it again |

- The directory of the delivery knows which characters are hidden, from the events of the hidden engine (`CharacterHidden`, `CharacterShown`), and from its copy at the start. A hidden character has no zonelayer tag, so a command of a player to it is dropped.

### 6. Time runs on while a character is hidden

- `Character.Elapse(milliseconds)` takes the real time that passed (the clock of the hidden engine at the show, less `HiddenAtUnixMilliseconds`) from the milliseconds that `Leave` left:
  - from each cooldown of a skill and of an item, down to 0 (ready);
  - from each modifier that ends; a modifier that has ended keeps 1 ms, as `Leave` does, so it ends at the first tick where the character enters and is told as `CharacterModifierRemoved{Reason: expired}`.
- It is never left at 0, which `Arrive` reads as "never ends".
- A clock that was never set (`UnixMs` 0) takes nothing off.
- The real time goes on through a restart of the server, so this holds across one.

### 7. The adapter

- `GuestCharacterRemover` becomes `ReleasedCharacterSender`. What it sends comes from a table by the kind of the account (R0):

| Kind | When the claims are released |
|---|---|
| `temporary` | `ZoneLayerCharactersRemoveCommand`, then the account is deleted |
| `guest` | `ZoneLayerCharacterHideCommand` |

- A player with no account (deleted before the claims were released) is removed too. An account that cannot be read is taken for a guest, so a character that is kept is never lost.
- The kind comes through a port of the adapter, `Accounts{KindOf(PlayerID), LinkCharacter(PlayerID, CharacterID)}`, which `cmd/game` joins to `auth`.
- `PlayerJoined` of a character that is hidden, with a connection that holds its player, sends `HiddenCharacterShowCommand`.
- `PlayerJoined` of a new character of a guest links it (`LinkCharacter`).
- At the start, `removeWhoWasPlayed` becomes `settleWhoWasPlayed`:
  - the character of a temporary account, or of an account that is gone, is removed;
  - the character of a guest that stands in a zonelayer is hidden;
  - every link of a guest's character is written again if it is missing.

### 8. The client

- `net/guestToken.ts` reads the token from the cookie, or makes it and writes the cookie.
- `Credentials` is `{temporary: name}` or `{guest: token}`.
- With a cookie, the client logs in with `Hello.guest`. Then `Welcome.has_character` decides: it enters at once with `EnterWorld{}`, or it shows the form.
- With no cookie, it shows the form (name and group), then makes the token.
- A build for development (`import.meta.env.DEV`) has a button "Temporary account" on the form. Its words are in `vi.json` and `en.json`.

## Cases

| Case | What happens |
|---|---|
| A guest closes the tab and opens it again | it logs in with the cookie and enters at once, at its zonelayer and its place, its inventory whole |
| The zonelayer is gone or full | the character comes back at the spawn of the first zone |
| The server starts again | the characters of the guests are hidden, those of the temporary accounts are removed |
| A guest used a skill with 10 s of cooldown and comes back 4 s later | 6 s are left |
| A buff ended while the character was hidden | it is removed when the character comes back |
| A cookie whose account is gone (the database was deleted) | a new account is made from the token; `has_character` is false, so the form shows |
| `Hello.temporary` in production | 4002 |
| A character dies and its player leaves | it is hidden, and comes back healed at the spawn |

## Order of the work

| # | Step |
|---|---|
| 1 | This design in the plan |
| 2 | Auth: the flags, `temporary` renamed, `authsqlite`, the guest's token, `temporary` refused outside development, `Welcome.has_character`, the protocol |
| 3 | Game: the hidden engine and its three actions, `Character.Elapse`, the world that asks for the engine, the adapter that hides and shows, the link of a character, `settleWhoWasPlayed` |
| 4 | Client: the token in a cookie, coming back at once, the button for a temporary account in development, the words |

Each step is one pull request, passing `make ci` and `make client-ci`.

## Tests

- `-environment`: a wrong value stops the start.
- `auth`, on `authmemory` and on `authsqlite`:
  - a new token makes an account, and the same token gives the same ID;
  - a token of the wrong shape is refused;
  - `temporary` is refused when it is closed;
  - an ID is never given twice, also after a delete;
  - the temporary accounts are deleted at the start.
- `Character.Elapse`: a cooldown goes down to 0 and no lower; a modifier that has time left goes down; one that ended keeps 1 ms and does not become endless; a clock never set changes nothing.
- The hidden state: R13, aliasing, and a replay keeps the hash.
- The three actions, as a table: hidden and shown at the same place; a full zonelayer and a zonelayer that is gone give the spawn; a dead character; the cooldown and the buff above.
- `server/game`:
  - a guest whose connection closes is hidden, and the same token brings it back to its place;
  - a temporary account whose connection closes is removed with its character;
  - a server that starts again on its directory keeps the characters of the guests, hidden, and removes the temporary ones.
- The gateway: `Hello.temporary` in production is 4002, and `has_character` is right.
- In Chrome: a guest walks somewhere, closes the tab and opens it again; the server is started again; a temporary account; a skill used just before leaving.

## Choices of the owner

| Choice | Decided |
|---|---|
| The database | sqlite3, one adapter behind `auth.Store`, replaced by Postgres only when there are many players |
| Where the character is kept | in the states (checkpoints and event log); the database holds the account and its link to the character |
| The token of a guest | made by the client, kept in a cookie that JavaScript writes, sent in `Hello`; the server keeps its hash |
| The flow of the client | with a cookie it enters at once; with none it shows the form; a button for a temporary account in development |
| Where a character comes back | its place when its zonelayer still exists and has room; the spawn of the first zone otherwise |
| The names | `temporary` for the account that is not kept, `guest` for the one that is |
| Development or production | the flag `-environment`, with no `.env` |
| Time while hidden | the cooldowns and the modifiers run on in real time, built with the hidden engine |
