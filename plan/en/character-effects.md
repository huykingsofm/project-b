# Character effects

Status: `agreed` (approved by the owner on 2026-12-10; the sizes and numbers are samples that I chose).

A character shows a **visual effect** and plays a **sound** at its feet when it goes up a level, when it goes up a step of its cultivation (a breakthrough that succeeds) and when a breakthrough fails. Everyone who sees the character sees and hears it, not only its player.

## What there is today

| Where | What |
|---|---|
| `CharacterBreakthroughResult` | the player alone is told if its breakthrough went through ([breakthrough](breakthrough.md)) |
| `PublicChanged`, `OwnChanged` | what everyone who sees a character knows of it changes (its major realm), and the level goes with the own stats |
| `CharacterSaid` | the model of an event that is told to whoever sees a body (sight owners), with a kind and no text ([chat bubbles](chat-bubbles.md)) |
| `effect/skill/*` | pictures of skill effects, sprite strips made with [pixelfx](https://github.com/patch-gg/pixelfx) (MIT), played by the views of the flights |
| `tools/sfxgen` | the sounds of the game, each a recipe in code, encoded to Ogg |

## Decided by the owner

1. Three effects, each with a visual effect and a sound: **level up**, **breakthrough success** (going up a step), **breakthrough failure**.
2. The effects are **made new** for the game, in the way of [pixelfx](https://github.com/patch-gg/pixelfx) of patch-gg (an effect is code that draws pixels over time and exports a sprite sheet): nothing of its code or its pictures is used.
3. **Everyone who sees the character** sees and hears them.

## Design

- **Art.** A small generator in `clientdraft/character-effects/` (Node, no dependency) draws each effect frame by frame in pixels with a seeded generator, so it is the same each time, and writes a sprite strip (a grid of cells, 30 frames a second, the feet at the anchor of a cell). Level up: a ring of gold light spreads on the ground, a column rises from it with rings climbing it and sparks, and a burst of stars ends it. Breakthrough success: a magic circle of jade and white turns on the ground, a spiral of qi climbs, a pillar opens and a ring of light bursts out. Breakthrough failure: a circle of red and violet flickers and cracks, shards fly out, dark smoke rises and thins. The strips are made into pictures `effect/character/<name>` of the art file; the pictures of the world are not in git and go to the CDN with `worldpush` ([art storage](art-storage.md)).
- **Book.** The character that sits on the page of the breakthrough of the book shows the same effects when they are its own: the book draws the strip from the feet of the sitting character, as large as the character is drawn, once; it is not drawn when the player asked for reduced motion.
- **Wire.** `CharacterEffect { entity_id, kind }` (server to the clients that see the character), `kind` the enum `CharacterEffectKind` (`LEVEL_UP`, `BREAKTHROUGH_SUCCESS`, `BREAKTHROUGH_FAILURE`). It is told as an event of the zonelayer to whoever sees the body, like `CharacterSaid`, and carries no art or sound: the client maps the kind to a picture and a sound.
- **Server.** The simulation raises `CharacterEffectShown` where it already knows the fact: in the breakthrough action (success and failure) and where the level of a character goes up (the potential and level are raised in `character_progress_raise`). Nothing in the state changes, only an event is told; the player is still told `BreakthroughResult` as before.
- **Client.** `render/characterEffects.ts` plays the strip over the entity at its feet, once, in the scene over the characters, and removes it when its last frame has shown; an effect follows the character while it moves. The client plays the sound at the position of the entity with the sound mixer, as it does for the others (`ownership` and distance as today). A setting is not needed: the effects are part of the game; the sound follows the volume of the sound effects.
- **Sounds.** Three recipes in `tools/sfxgen/synth`: `level-up` (a short rising chime, three notes), `breakthrough-success` (a long rising sweep that opens on a bright chord), `breakthrough-failure` (a low falling tone with a dull crack), each under a second and a half, soft enough not to tire, added to `audio.json`.

## What the change touches

`proto/game/v1/game.proto`, the event and its encoder, the raising of the event in the breakthrough action and in the raise of a level, with their tests, `tools/sfxgen`, `world/configs/art.json` and the art folder, `audio.json`, the client decoder, `render/characterEffects.ts` and its tests, the docs of the protocol, the client and the sight. One pull request, which passes `make ci` and `make client-ci`.

## To confirm

- the look of the three effects (the owner sees each as a picture before it is joined to the game);
- the size of a cell (160×176 pixels) and the number of frames (at most 60 for each effect).
