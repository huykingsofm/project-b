# NPCs

Status: agreed (the owner chose on 2026-12-12: on the server; the villages, the towns and the sects; a click to talk; the pig of Willow Landing a farm animal), and built (2026-12-12), not merged. The code calls an NPC a **townsfolk**.

People and animals of the world that no player plays and nobody fights: a village chief at the square, a porter walking the quay, a pig in a yard. Each stands or walks its own way, every player sees it at the same place, and a player who right-clicks it walks up and reads what it says.

## Decided by the owner

1. NPCs are characters of the server, in the zonelayer, so every player sees the same one at the same place, and talks, shops and quests can be added on them later.
2. This time they stand in the six villages (by the roles of the handover), and walk the ways of `crowd.json` in the six towns and the six sects. The spirit veins and the forbidden lands come later.
3. A player right-clicks an NPC to talk: a panel with its name and what it says.
4. The pig of Willow Landing is a farm animal NPC: it walks its yard, and nobody fights it. The pig monster (piglet, student) stays as it is.

## Design

### 1. What a townsfolk is

- A new species, `SpeciesTownsfolk` (4): a character that no player plays and that is never a target. `Species.IsMonster` is every species but the person and the townsfolk. Auto mode never picks it (`IsTarget`) and never flees from it (only a person is a threat); a skill cast at it is refused; a hit on it does nothing; it never respawns, since it never dies.
- Its look is a number, `LookID`, as a person's is, but counted in `townsfolk.looks` of the configuration (from 1), not in `player.looks`: the species says which list. The protocol is unchanged: `CharacterDetail.look_id` and `species` tell it.
- Its name is the word of its role (`porter`, `ferry_chief`), sent as `CharacterDetail.name`; the client shows `townsfolk.<name>.name` of the text, and its talk is `townsfolk.<name>.talk`. Many townsfolk share a role (eight porters), so they share a name and a talk, and each has its own look.
- Its stats are the configuration's: `townsfolk.walk_speed_per_second`, `townsfolk.radius` and `townsfolk.visibility`; its health is 1 and never taken. Its visibility is `all`, so every client of the zonelayer holds all its townsfolk, wherever its character is.

### 2. Where they are: the world file

`townsfolk[]` of the world file, beside `spawners[]` (places only, R7: the timings are in the configuration):

| Key | What |
|---|---|
| `zone` | the number of its zone; every zonelayer of the zone has it, from when the zonelayer is made |
| `name` | the word of its role, small letters, digits and `_` |
| `look` | the name of its look in `townsfolk.looks` |
| `way[]` | its points `{x, y}` in units: one point stands it there; more walk it to the last and back, again and again |
| `facing` | for one that stands, the way it faces (0 to 15, east first, clockwise) |

`worldfile` checks that the zone is there, that the name is a word, that the look is one of `townsfolk.looks`, that the facing is one, that the way has a point, and that each point is inside the map and free for a body of `townsfolk.radius`. The zone holds its townsfolk (`zone.State.Townsfolk`), which `WorldZoneAddCommand` gives it.

### 3. How it walks

- `ZoneLayerPopulateAction` makes each townsfolk of the zone when the zonelayer is made (with the static entities), by `WorldCharacterCreateAction`, at the first point of its way. It is never removed: it does not die.
- `ZoneLayerTownsfolkWalkAction`, for each townsfolk whose way has two points or more: one that stands still waits a random time between `townsfolk.pause_min_milliseconds` and `townsfolk.pause_max_milliseconds` (the random of the engine, so a replay is the same), then walks to the next point by the way the server finds (the same move as a person's), turns back at an end, and looks again each `townsfolk.reaction_ticks` ticks.
- The way between two points is found by the server, so a point needs only to be free; one that cannot be reached is left for the point after it.

### 4. The art

`townsfolkLooks[]` of the art file, each `{name, manifest}`, a manifest in the format of the person looks, with the actions `stand` and `walk`, under `character/townsfolk/<name>/`. `worldpush` puts their atlases in the catalog as the person's are (`actor/<name>/0/<action>`), lists them in `townsfolkLooks` of the catalog by name, and loads them with the zone that has them. The 62 looks of the handover (9 chiefs, 32 trades, 20 townsfolk, the pig) are made from its PNG at 120-px cells, and named in English (`ferry-chief`, `porter`, `farm-pig`); the pig stands with its eating columns. Like all art, they are not in git and not on the CDN yet.

### 5. The client

- A townsfolk is drawn as a person is (`ActorRig`), by its look in `townsfolkLooks` of the catalog, with its name over it in amber and no health bar, and an amber dot on the minimap (`ui/marker/townsfolk`).
- A right click on a townsfolk walks the character to it (`app/talkOrder.ts`, an order as the attack's, following it while it walks) and, within 64 units of its body, opens the **talk panel** (`ui/talkPanel.ts`, an overlay like the book and the settings, so `Esc` closes it): the name of its role, its talk and a goodbye button. It closes when the character is more than 192 units away or the townsfolk is gone. A left click with a skill never aims at a townsfolk. The tooltip of a townsfolk says its name and "right click to talk".
- Nothing of talking goes to the server: the words are in the text, by the name of the role. A talk that changes something (a quest, a shop) will be a command, designed then.

### 6. The townsfolk of this time

225 townsfolk of 68 roles, placed by a script from the handover:

- **Villages:** the chief and the trades of the handover's table, at places chosen by the buildings they name (a ferry chief at the dock of Willow Landing); most stand, some walk a short way; the pig walks three points of a yard of Willow Landing.
- **Towns and sects:** the ways of `crowd.json` as they are (pixels of the handover are units; one point was moved to a free place), each given a look of its role, so the same role has several looks.
- **Words:** a name and a talk of one or two sentences for each role, in Vietnamese and English: sample content (R2) that the owner changes in the text.

## Later

- Talks with choices, shops and quests (commands to the server).
- Townsfolk of the spirit veins and the forbidden lands.
- Lines that a townsfolk says by itself in a bubble.
