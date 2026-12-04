# Art storage

Status: `pending approval` (proposed 2026-12-04). It moves every picture of the game out of the repository and the client to an object store (Cloudflare R2, bucket `project-b`) behind a CDN, so the client holds only the page and its code, and the server's configuration says which picture is which. Nothing of it is built.

## What there is today

| Pictures | Told by | Served by |
|---|---|---|
| **Of the world**: the tilesets of the ground, the sprites of the things, the minimap of each map | the art file and the map files of the world ([world file](../../docs/world_file.md)); the clients get their URLs in `GET /world/art.json` | the server: `GET /world/assets/<path>` from the `cwd` of the world |
| **Of the client**: the bodies, the gear, the rabbit, the mist, the HUD (portraits, icons, buttons, markers, the frame of the minimap), the cursor | the code of the client: paths written in `render/assets.ts`, `ui/hud.ts`, `ui/minimap.ts`, `ui/autoButton.ts`, `render/mist.ts`, `hud.css` and `index.html` | Vite, from `client/public/assets/` (and they are in Git) |

## What it is to be

1. **The server's configuration tells every picture.** The art file gets a list `ui` (`id`, `image`: a path counted from the `cwd`, like the pictures of the art) for the pictures that the client draws by name (`body.east`, `gear`, `rabbit`, `mist.haze`, `hud.portrait.style-0-base-1`, `hud.icon.stat.speed`, `hud.auto.on`, `hud.minimap.frame`, `cursor`, …). `GET /world/art.json` holds one more table, `ui`, from the id to the URL. The client has no path of a picture in its code, only ids.
2. **One base URL.** The art file gets `baseUrl` (the address of the CDN). `assetURL(path)` is `baseUrl` followed by the key of the picture. With no `baseUrl` the server gives the pictures from the disk, as it does today (development, tests, a world with no store).
3. **A key has the hash of the picture.** The key of `bodies/east.webp` is `bodies/east.<first 12 hex of its sha256>.webp`, so an object never changes and is cached for good (`Cache-Control: public, max-age=31536000, immutable`); a changed picture is a new key, and nothing is purged. The paths in the art file and the map files stay as they are; the keys are in the **manifest** `art-manifest.json` (in the `cwd`: path → key), written by the tool below and read by the server when it starts. A picture that the world names and the manifest has not is an error when `baseUrl` is set, as a picture that is not a file is today (`CheckParts`).
4. **The tool `tools/artpush`.** It reads the world file, collects every picture it names (art, minimaps, `ui`), works out the key of each, uploads the ones the bucket does not have (`aws s3 cp --profile r2`, with the content type and the cache header), and writes the manifest. `-dry-run` says what it would upload; `-verify` asks the CDN for each URL and checks the status, `image/*` content type and the CORS header. It runs the `aws` program (no library of S3 in the module), takes the profile and the bucket as flags (`r2`, `project-b`), and reads no secret itself: the keys are in `~/.aws/`, outside the repository.
5. **The client serves only the page and its code.** `hud.css` becomes part of the bundle that Vite builds (imported from `src/`), and its one picture (`equipment-idle`) is set from a CSS variable that the code fills from `ui`; the cursor of `index.html` is set from `ui` once `art.json` is read. `client/public/assets/` is gone. The client reads `art.json` first, shows a waiting screen, loads the pictures it needs at once (bodies, gear, ground, the HUD of the player) and the others (portraits of the other looks) when they are needed. An id that `ui` has not is an error that names the id.
6. **Not in the game.** The pictures, the manifest and `baseUrl` are not a state, an event or a command: nothing of it is in the log, the checkpoints or the hash, and a replay does not change.

## Where the files are

- The art leaves Git (decided by the owner on 2026-12-04: it is committed until the store has it, and removed after). The pictures of the client move from `client/public/assets/` to the `cwd` of the world (`.world/`, which Git does not track), where the art of the world already is. A world with no `ui` list (the test worlds) is valid; a client that needs a picture it has no id for stops with the message above.
- `art-manifest.json` is written by `artpush` next to the art file and is not committed (it follows the pictures).

## What is on the owner's side

- The bucket `project-b` and a token for it (done), the profile `r2` of `~/.aws/` (done), the CDN in front of it (done).
- CORS on the CDN for the origin of the page (and `http://localhost:5173` in development): `GET` and `HEAD`, since the pictures are textures of WebGL.
- Where the page is served from, and how it reaches the server for `/ws` and `/world/art.json` (the same origin through a proxy, or the server sends `Access-Control-Allow-Origin`; today Vite proxies both).

## Order of the work

Each step is one pull request, passing `make ci` and `make client-ci`.

| # | Step | Gives |
|---|---|---|
| 1 | Server: `baseUrl`, the manifest, `ui` in the art file and in `art.json`, `CheckParts` for them; tests in `worldfile` and in `cmd/game`; [world file](../../docs/world_file.md) | the document tells every picture, with or without a store |
| 2 | `tools/artpush` with `-dry-run`, `-verify` and a test with a fake `aws` | a way to put the pictures in the bucket and to know they are there |
| 3 | Client: the pictures by id from `art.json`, `hud.css` in the bundle, the cursor and the CSS variable; `client/public/assets/` removed; the integration tests and `docs/client.md` | the client serves only the page and its code |
| 4 | The first upload, the world's `baseUrl` set, and the pictures removed from Git | the game runs from the CDN |

## Choices of the owner

| Choice | Options | Proposed |
|---|---|---|
| Where a hash goes | in the manifest, the files of the world unchanged; or written into the art and map files | the manifest (the files that the owner writes are not rewritten by a tool) |
| A folder for a version in the keys | `v1/` before the key, or none | none: the hash is the version |
| The CSS of the HUD | in the bundle; or on the CDN with the pictures | in the bundle |
| How the page reaches the server | one origin through a proxy; or CORS on the server | one origin, if the host allows it |
| What artpush may do besides uploading | nothing; or remove keys that no manifest holds (`-prune`) | nothing for now: old keys cost little, and a prune is a later job |

## Risks

- **The CDN or the store is down:** no picture is drawn. The waiting screen says so after a time limit, and `baseUrl` left empty goes back to the disk (a way back for a bad day).
- **CORS wrong:** Pixi fails to make a texture from a picture of another origin, with no picture and a message in the console. `-verify` checks the header.
- **A picture that is replaced on the same key:** impossible by the hash, but a CDN that ignores the cache header of the object would hold an old one: it is set at the CDN too.
- **The history of Git keeps the art** that was committed (about 4 MB more than before this work); removing the files does not shrink it.
