# Chat bubbles

Status: `agreed` (approved by the owner on 2026-12-10; the numbers under "To confirm" are samples that I chose).

A character shows a **pixel bubble** with a line above its head, for a few seconds: a line it says by itself at random, a line that an event of its life makes it say, and the text that a player types in the chat. Today only the characters of the players say lines; the design holds for any character (a monster, an NPC), which gets the same message from the simulation when its AI says something.

## What there is today

| Where | What |
|---|---|
| `Chat`, `ChatMessage` | a player types a line; everyone in its zone (or the group, or one person) is told it with the name of the sender, and the client writes it in the chat log |
| `render/characterViews.ts` | the name and the status bars over the head of each character, in the world space of the scene |
| fonts | `noto-sans` and `noto-serif`, each in three subsets, in `world/configs/fonts/fonts.json` |
| NPCs | none: the monsters are the only characters that no player plays |

## Decided by the owner

1. Any character may say lines. For now only the characters of the players do.
2. The events that make a character speak include a breakthrough that succeeds or fails, its death, and learning a skill. A character speaks, and chats, **also when it is dead**.
3. **Only whoever has sight of the character sees the bubble** (the sight of the character itself, or of its group when the group shares its sight): the server tells it as it tells any event of an entity.
4. A line is said **at random once the character has been idle for more than 60 seconds, and then once every 10 seconds** while it stays idle; and **when an event happens** to it. For each event the client holds a few lines and picks one at random.
5. The **client** works out when to speak and which line, and **tells the server**; the server tells whoever sees the character.
6. The font is **Liberation Sans Bold**, size 11 (OFL; chosen by the owner for its clear Vietnamese marks over Tiny5 and Pixelify Sans, whose marks run together or are missing); the frame of the bubble is drawn in pixels too.
7. **A line is short**, and the bubble cuts what it draws to a number of letters. A typed chat longer than that is shown as **"bla bla"**.
8. The bubble is **partly transparent**, and **the mouse goes through it**: a monster, a person or an item under the bubble is still picked.
9. The letters appear **one by one**, with a **sound** of speaking as they do. The bubble stays **5 seconds** (after the last letter) and goes.
10. **A line that comes while another is on:** the first is shown whole at once, quickly, and then the new one is written.

## Design

- **Wire.** `Say { kind, variant }` (client to server): `kind` is an enum of what made the character speak (`BUBBLE_KIND_IDLE`, `ATTACK`, `HURT`, `KILL`, `LOW_HEALTH`, `DEATH`, `RESPAWN`, `LEARN_SKILL`, `BREAKTHROUGH_SUCCESS`, `BREAKTHROUGH_FAILURE`), `variant` the number of the line that the client picked. `Said { entity_id, kind, variant }` (server to the clients that see the character). The server carries **no text**: each viewer writes the line in its own language from `kind` and `variant` (the number of its lines of that kind taken as the modulus), so a Vietnamese player and an English one both read the same bubble in their own words.
- **Server.** `ZoneLayerCharacterSayAction` (R0: a command like any other, `Actor` the character): refused for a `kind` that is none, and for a character that said something less than `player.say.min_interval_milliseconds` ago (R3: what comes from outside is not trusted; the number is a variable of the configuration, not told in `Welcome`). A dead character may say. It raises `CharacterSaid`, told to whoever sees the body ([sight](../../docs/sight.md)); a body that is off the ground (a dead person after the corpse time) is seen by nobody, so its line is not told, but its own client shows it. A monster or an NPC says something by the same event, raised by its own action.
- **Typed chat.** The client shows a bubble from each `ChatMessage` of the scope zone or group (not the private one) whose sender it sees; no new message. A text of more than `MAX_BUBBLE_LETTERS` (24) letters is shown as `bla bla` (the same in each language; the chat log keeps the whole text). The lines of the table are short (at most that many letters, checked by a test of the language files), and the bubble cuts any text over the limit all the same.
- **Client.** `render/bubbles.ts`: one bubble for each character, over its name, in the world space (it follows the character and scales with the zoom); it is not part of what the mouse picks. The text is written letter by letter (about 30 ms a letter) with a short blip for each letter (a sound of the sound table, `ui` kind, made by `tools/sfxgen`, not more than one in 60 ms); it stays 5 seconds after the last letter and fades in the half second before. A line that comes while one is on or waiting: the one on is finished at once (a quick run of the rest of its letters, 200 ms at most) and the new one begins; lines that come in a burst wait in a queue of 3, the oldest dropped. The own character says a line at random after 60 seconds of idling (not walking, fighting, casting or in seclusion; any of these starts the count again), then every 10 seconds while it stays idle; and on each event of the table above, at most once in 5 seconds for each kind, and by a chance that is smaller the more often the event happens (an attack 1%, a hit taken 1%, a kill 10%, the rare ones 100%), so that a fight is not noise. Each time it sends `Say`, and shows its own bubble when the server's `Said` comes back, as the others see it. The lines are words of the client, `ui.bubble.<kind>.<n>` (n from 1, as many as the file has), in `en.json` and `vi.json`.
- **Settings.** A switch "Show chat bubbles" in the general tab (on by default), kept in the preferences of the browser; it hides every bubble and mutes its blips, and the own character still sends its lines.
- **Font.** `tiny5-*.woff2` (latin, latin-ext, vietnamese) added to `fonts.json` by the tool that publishes the fonts.

## What the change touches

`proto/game/v1/game.proto` (`Say`, `Said`, `BubbleKind`), the command and the action and the event of the zonelayer with their tests, the encoder and the gateway, `client/src/render/bubbles.ts`, the client decoder and the events that make a line (`hit taken`, `killed`, `breakthrough result`, and the like), the settings tab, `en.json` and `vi.json`, `world/configs/fonts`, the configuration (`player.say.min_interval_milliseconds`), and the docs of the protocol, the client, the gateway and the sight. One pull request, which passes `make ci` and `make client-ci`.

## To confirm

- the kinds above, and how many lines each has to begin with (3 to 5); the owner named the breakthrough, the death and learning a skill, the others are mine;
- the numbers that I chose: 24 letters at most, 30 ms a letter, 5 seconds between two lines of one kind, 1.5 seconds between two `Say` that the server takes, a queue of 3;
- the sound of the blip is made by the tool `sfxgen` (one short tone, a pitch that changes a little for each letter); say so if a recorded sound is wanted instead.
