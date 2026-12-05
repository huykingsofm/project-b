# Art storage

Status: `done` (approved by the owner on 2026-12-04; the pictures went to the CDN on 2026-12-04). It moves every picture of the game out of the repository to an object store (Cloudflare R2, bucket `project-b`) behind a CDN, and makes the pictures the client's own, as most online games do: the server keeps the rules and tells only IDs, and the client finds the picture of an ID in a **catalog** that it reads from the CDN. The client serves only the page and its code.

## What there is today

| Pictures | Told by | Served by |
|---|---|---|
| **Of the world**: the tilesets of the ground, the sprites of the things, the minimap of each map | the art file and the map files of the world ([world file](../../docs/world_file.md)); the server checks them and gives the clients their URLs in `GET /world/art.json` | the server: `GET /world/assets/<path>` from the `cwd` of the world |
| **Of the client**: the bodies, the gear, the rabbit, the mist, the HUD (portraits, icons, buttons, markers, the frame of the minimap), the cursor | the code of the client: paths written in `render/assets.ts`, `ui/hud.ts`, `ui/minimap.ts`, `ui/autoButton.ts`, `render/mist.ts`, `hud.css` and `index.html` | Vite, from `client/public/assets/` (and they are in Git) |

The client cannot draw the HUD before it has read `/world/art.json` from the server, and the server knows the address of every picture although it draws none.

## How games do it

- The server keeps the rules and the places (cells, walls, spawn points, exits) and tells IDs: the number of a zone, the type of a static entity, the species of a monster, later the body and the gear of a character. It knows no picture and no URL.
- The client owns what is drawn. A game on the web keeps it on a CDN with a catalog (the Addressables of Unity, the asset manifest of a web build): the catalog says, for an ID, the URL of its picture and how it is drawn. A new picture or a new world is published to the CDN with a new catalog, with no new build of the client and no change of the server.
- The HUD is in the catalog that the client reads when it starts, so it is drawn before the player has entered any world.

## What it is to be

1. **The server tells no picture.** It does not read the art file, the art of a map (its layers and minimap) or the art of a type, and it has no `GET /world/art.json`, no `GET /world/assets/` and no `baseUrl` or manifest. What it tells the clients is what it tells today in the states: the number of a zone, the type of a static entity, the species, the ID of a character. The files of the world keep the art where the author writes it (the art file, the `art` of a map, the `art` of a type): it is read by the tool below, not by the server.
2. **The catalog.** One JSON document that says everything the client draws. A picture has an ID that is a path, and the first parts of the path are its kind, as the resource paths of other games are (`minecraft:entity/…`, `/Game/Characters/…`):

   | Branch | IDs | How it is drawn | Loaded |
   |---|---|---|---|
   | `ui/` | `ui/minimap/frame`, `ui/marker/self`, `ui/auto/combat`, `ui/icon/stat/speed`, `ui/icon/realm/mortal`, `ui/portrait/style-0-base-1`, `ui/cursor` | the URL | before the login |
   | `character/human/` | `character/human/body/east` (one for each of the nine views), `character/human/gear` | an atlas: the size of a cell, the columns | when the player enters |
   | `character/monster/` | `character/monster/rabbit` | an atlas: the size of a cell, the clips (rows, columns, frames) | when the player enters (later: when a monster of the species is first seen) |
   | `ground/tileset/` | `ground/tileset/terrain-1` | the size of a tile, the columns, the padding | when the player enters (later: with the zone) |
   | `ground/sprite/` | `ground/sprite/bridge-1-1` | the anchor | when the player enters (later: with the zone) |
   | `effect/` | `effect/mist/haze`, `effect/mist/streak-1` | the URL | when the player enters |
   | `minimap/` | `minimap/zone-1` | the URL | with the zone, by the browser |

   The server tells numbers, so the catalog has three tables from a number to IDs:
   - `species`: for each species by number, the ID of its atlas (`1` → `character/monster/rabbit`), from the name of the species in the world file. A new species is a picture and a line of the world file, and no change of the client.
   - `types`: for each type of static entity by number, its sprite, whether characters walk over it, and its foot.
   - `zones`: for each zone by number, the layers of its ground (each naming its tileset) and its minimap.

   An ID that the catalog has not is an error that names the ID.
3. **A key has the hash of the picture.** The bucket has a folder for each kind of media: the pictures are in `images/` and the songs and the sounds in `audio/` ([music](#music)). The key of a picture is `images/`, its ID, the first 12 hex of its sha256 and its extension: the key of `character/human/body/east` is `images/character/human/body/east.<hash>.webp`, so a picture never changes on its key and is cached for good (`Cache-Control: public, max-age=31536000, immutable`); a changed picture is a new key, and nothing is purged. The catalog is at a fixed key, `images/catalog.json`, with `Cache-Control: no-cache`, so a client always asks for it again and gets the new pictures as soon as it is published. A picture that the catalog no longer names, because it was replaced or dropped, is deleted from the bucket after the new catalog is put (`aws s3 rm --profile r2`, the keys that the old catalog names and the new one does not), never left beside the new one; a picture that the client of `main` still asks for is replaced only after the change that stops asking for it is merged, since every built client reads the one catalog.
4. **The tool `tools/artpush`.** It reads the world file and its art (the art file, the maps, the types), checks what the server used to check and the kinds (every picture is a file, no ID is used twice, an ID is under a branch of the table above, a type names a sprite that exists, a species has an atlas), works out the key of each picture, uploads the ones the bucket does not have (with `tools/objectstore`, which `tools/audiopush` shares) (`aws s3 cp --profile r2`, with the content type and the cache header), and writes the catalog and uploads it last, so that it never names a picture that is not there yet. `-dry-run` says what it would upload; `-verify` asks the CDN for the catalog and each URL in it and checks the status, the content type and the CORS header; `-local <dir>` writes a catalog whose URLs are the files on the disk, for development. It runs the `aws` program (no library of S3 in the module), takes the profile and the bucket as flags (`r2`, `project-b`), and reads no secret itself: the keys are in `~/.aws/`, outside the repository.
5. **The client reads the catalog first.** Its URL is given when the client is built (`VITE_CATALOG_URL`, the CDN in production); in development Vite serves the catalog of `artpush -local` and the pictures of the `cwd` of the world. The page shows a waiting screen, reads the catalog, loads `ui/` and draws the HUD and the cursor before the login, then loads each branch when the table above says. Every number that the server tells is looked up in the catalog, and the client branches on no species: what a monster looks like is its atlas. `hud.css` and the styles of the page are part of the bundle that Vite builds, and the one picture of `hud.css` (`equipment-idle`, of the equipment panel that is not built) is a CSS variable that the code of that panel will set from the catalog. `client/public/assets/` is gone.
6. **Not in the game.** The pictures and the catalog are not a state, an event or a command: nothing of them is in the log, the checkpoints or the hash, and a replay does not change.

## Music

The songs and the sound effects are kept like the pictures, beside them in the same bucket, with one catalog of their own (the songs decided by the owner on 2026-12-05, and the sound effects beside them on the same day).

- **The audio file of the world** (`audio` of the world file, [world file](../../docs/world_file.md)) names the songs and the sounds, each with an ID and its file in the `cwd`, the playlist of each zone by its number, and the sounds of each skill (cast, hit) and item (use) by its name; a map holds places only, so the playlists are not in a map. A zone with no playlist is silent.
- **The folder `audio/`.** The key of a song is `audio/music/<id>.<12 hex of its sha256>.ogg` and of a sound `audio/sfx/<id>.<hash>.ogg` (`Cache-Control: public, max-age=31536000, immutable`), and the catalog is `audio/catalog.json` (`no-cache`): `songs` by ID (`music/<id>` → `url`), `zones` by number (the IDs of the songs), `sounds` by ID (`sfx/<id>` → `url`), and the sounds of each skill and item by its number. The songs are Opus at about 96 kbps and the sounds at 64 kbps, in an Ogg file.
- **The tool `tools/audiopush`** reads and checks the audio file (`tools/audiopush/audiofile`: every song and sound is a file, no ID twice, a playlist names only songs that are there, every zone is a zone of the world, every skill and item is one and names only sounds that are there; an error names what is wrong), puts the songs and the sounds that the bucket has not, puts the catalog last, and then deletes the keys under `audio/music/` that the new catalog does not name: the client names no song in its code, so a song that the catalog no longer names is asked for by no client. The sounds are not deleted by it, as the pictures are not: the client names some of them in its code. It has the flags of `artpush` (`-world`, `-base-url`, `-bucket`, `-profile`, `-aws`, `-dry-run`, `-verify`, `-local`, `-local-prefix`, which is `/audio/`, and `-origin`, with which `-verify` checks that the page may fetch the catalog and each sound); `-verify` checks the status and that each song and sound is `audio/`. An `<audio>` plays a song of another origin without CORS, but the page fetches a sound to decode it, so a sound needs the CORS of the bucket.
- **The tool `tools/sfxgen`** makes the sounds from recipes in code (`tools/sfxgen/synth`: noise and tones through filters and envelopes, all soft, the steps the softest; the same recipe always gives the same samples) and encodes them with `ffmpeg` into the `cwd` of the world, where Git ignores them. A sound made by hand later replaces its file, with the same ID.
- **The shared code `tools/objectstore`**: the key with the hash, the content type (`.ogg` is `audio/ogg`), the URL at the CDN, the list of the keys of a folder, the upload of what is missing, the catalog put last with `no-cache`, the deletion of the keys that the catalog does not name under a prefix, and the reading of `-verify`. `artpush` and `audiopush` are each the part of their media; `artpush` deletes nothing by itself, since the client of `main` names pictures in its code.
- **The client** reads the catalog from `VITE_AUDIO_CATALOG_URL` (the CDN in production; in development Vite serves the catalog of `audiopush -local` at `/audio/catalog.json` and the files from the `cwd` of the world), plays the playlist of the zone that the player's character is in, and plays the sounds of what happens ([client](../../docs/client.md)). The server tells which skill a projectile and a hit are of (`skill_id`), and nothing of the audio itself: the audio is not a state, an event or a command, and a replay does not change.

## Where the files are

- The art leaves Git: it is committed until the store has it, and removed after (decided by the owner on 2026-12-04). The pictures that no map names are in the `cwd` of the world (`world/configs/`: the world is in Git, but its pictures and sounds are not, which Git ignores by their extension), in folders by their branch, and the art file names each with its ID and how it is drawn. The pictures that no code uses (most of the parts of the HUD, among them `equipment-idle`) are in `clientdraft/assets/game-unused/`, and go to the store when a feature uses them.
- The catalog of the store is written by `artpush` and is only in the bucket; the catalog of development is written by `artpush -local` to a folder that Git does not track.
- **The tool `tools/assetreview`** (`make review`) serves, on the machine only (`127.0.0.1:5180`; it refuses an address that is not of the machine), a page of the media of a world as the catalogs have them: every picture (an atlas played clip by clip or shown as a sheet of numbered cells, a sheet of frames played, the point a sprite stands on), song and sound, each with its key, a button that copies it, its file, and what the tables of the catalogs use it for (a species, a type, a layer or the minimap of a zone, an item, a skill, a playlist); one that no table names is named by the code of the client. It is no part of the client or of what is published. The translations are a medium to add to it.

## What is on the owner's side

- The bucket `project-b` and a token for it (done), the profile `r2` of `~/.aws/` (done), the CDN in front of it (done), and its address.
- CORS on the CDN for the origin of the page (and `http://localhost:5173` in development): `GET` and `HEAD`, since the catalog is fetched and the pictures are textures of WebGL.
- Where the page is served from, and how it reaches the server for `/ws` (the same origin through a proxy, or the server checks the origin; today Vite proxies it).

## Order of the work

Each step is one pull request, passing `make ci` and `make client-ci`.

| # | Step | Gives |
|---|---|---|
| 1 | The package `worldart` (moved to `tools/artpush/worldart` with step 4, once the server no longer reads the art): the art file with its pictures by branch, the checks of the art (moved from `worldfile`, with the branches and the atlas of each species), and the catalog with its tables of numbers, which `GET /world/art.json` gives and `render/worldArt.ts` reads; [world file](../../docs/world_file.md) | one catalog of every picture, checked |
| 2 | `tools/artpush`: the upload under `images/` and the catalog, `-dry-run`, `-verify` and `-local`, with a test with a fake `aws` | the pictures and the catalog in the bucket, or on the disk for development |
| 3 | Client: the catalog from `VITE_CATALOG_URL`, `ui/` before the login and the other branches right after it (loading the pictures of a zone or a species only when it is needed is a later optimization), every number of the server from the catalog, the atlas of a species in place of `SPECIES_RABBIT`; `hud.css` and the styles of the page in the bundle; `client/public/assets/` removed; Vite serves the catalog of development; the integration tests and `docs/client.md` | the client owns its pictures and serves only the page and its code |
| 4 | Server: the art file, the art of the maps and the types, `GET /world/art.json` and `GET /world/assets/` removed from the server; [world file](../../docs/world_file.md), [server](../../docs/server.md) | the server tells only IDs |
| 5 | The first upload to `https://cdn.derand.org`, `VITE_CATALOG_URL` set for the built client (`client/.env.production`, kept on each machine and not in Git), and `-verify`; the CORS rule of the bucket names the origins of development, and the origin of the game is added when it has one | the game runs from the CDN |

## Choices of the owner

| Choice | Options | Proposed |
|---|---|---|
| Who owns the pictures | the server's world tells them; or the client's catalog, the server telling IDs | the catalog (decided by the owner on 2026-12-04) |
| How a picture is named | a path whose first parts are its kind, with tables from the numbers of the server; or a flat name | a path by kind, with `character/human/` for the bodies and the gear that every human uses, a player or not (decided by the owner on 2026-12-04) |
| Where the pictures are in the bucket | in `images/`, beside the folders of the other media; or at the root | `images/` (decided by the owner on 2026-12-04) |
| Where the hash goes | in the keys of the catalog, the files of the world unchanged; or written into the art and map files | the catalog (the files that the owner writes are not rewritten by a tool) |
| How the client finds the catalog | at a fixed key with `no-cache`; or at a key with its hash, given to the client when it is built | a fixed key: a new world or picture needs no new build of the client |
| A folder for a version in the keys | `v1/` before the key, or none | none: the hash is the version |
| One catalog or one for each world | one for the game, with the zones of the world; or the HUD in one and each world in its own | one, while there is one world; split when a second world comes |
| The CSS of the HUD | in the bundle; or on the CDN with the pictures | in the bundle |
| How the page reaches the server | one origin through a proxy; or the server checks the origin | one origin, if the host allows it |
| What artpush may do besides uploading | nothing; or remove keys that no catalog holds (`-prune`) | nothing for now: old keys cost little, and a prune is a later job |

## Risks

- **The CDN or the store is down:** no catalog, so no picture and no HUD. The waiting screen says so after a time limit; a client built with the catalog of the disk is a way back for a bad day.
- **The catalog and the server do not agree:** the server tells an ID (a type, a zone) that the catalog has not, when a world changes and its art was not pushed. The client stops with the error that names the ID; pushing the art before the server starts with the new world prevents it.
- **CORS wrong:** the catalog is not read, or Pixi fails to make a texture from a picture of another origin, with a message in the console. `-verify` checks the header.
- **A picture that is replaced on the same key:** impossible by the hash, but a CDN that ignores the cache header of the object would hold an old one: it is set at the CDN too, and the catalog is kept out of the cache of the CDN.
- **The history of Git keeps the art** that was committed (about 4 MB more than before this work); removing the files does not shrink it.
