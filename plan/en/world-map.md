# World map

Status: `agreed` (the owner chose the shape on 2026-12-11, and the picture and the 28 zones on 2026-12-12; built).

A panel that shows every zone of the world and how they are joined, as a graph: a point for each zone with its name, and a line for each tunnel. The points and the lines glow and fade, and the point of the zone that the player's character stands in glows the most. It opens from a button beside the bag, and from its key.

## Decided by the owner

1. The place of each zone on the world map is in a file of its own, `world-map.json`, which the world file names: a file holds one kind of thing, and a map file holds only the places inside one map ([R7](../rule/r07-organization.md)).
2. The world map is a graph of points and lines, not a picture: a point is a zone, a line a tunnel between two zones. The points and the lines glow and fade, the point of the zone the character is in most of all.
3. It shows the name of each zone.
4. It opens from a button of the menu, beside the bag, the meditation and the settings, and from the key `N`.
5. The graph is drawn on a painted picture of the whole land (`ui/world-map/background`, from the owner), each point on the place of the picture that shows its zone; the lines and the names are drawn over it.
6. The world has 28 zones, in six groups that the picture shows: six villages for new characters on the rim, six towns, six sects, six spirit veins, three forbidden lands and the great forbidden land in the middle. The tunnels are those of the owner's plan: each village to a sect and two towns, each sect to two towns and a spirit vein, each spirit vein to two forbidden lands, and each forbidden land to the middle.
7. A new character starts in one of the six villages, which its player chooses when it makes it (`player.start_zones`).

## Design

### 1. The file

`world-map.json`, named by `worldMap` in the world file and counted from its `cwd`:

| Key | What |
|---|---|
| `width`, `height` | the size of the plane that the points are placed on, in its own units; the client fits it in its panel |
| `zones[]` | for each zone of the world, once: `zone` (its number, from 1), `name` (the name its words are found by: `zone.<name>.name`, a lower-case word with `_`) and `x`, `y` (its point on the plane) |

The lines are not written in it: each tunnel of the world file is a line between its two zones (two tunnels between the same zones are one line), so a fact has one home.

### 2. Who reads it

- **The server does not read it.** It is only for the client to draw, as the minimap is; the world file keeps its path, and `worldfile` checks nothing in it.
- **`tools/worldpush/worldmap`** reads and checks it: every zone of the world has a point, once; no point names a zone that is not there; the names are words with no two alike; every point is inside the plane. It adds the lines from the tunnels.
- **The catalog of the pictures** (`worldart`) tells it as `worldMap`: `width`, `height`, `zones[]` (`zone`, `name`, `x`, `y`) and `links[]` (`a`, `b`, the numbers of two zones). A world with no world map has none, and the client shows no button.
- **The text** (`worldtext`) asks every language for the name of each zone of the world map (`zone.<name>.name`), as it asks for the names of the content.

### 3. The client

- `ui/worldMapGraph`: the points and lines to draw, from the catalog and the zone of the character (which point is that zone). It knows nothing of the screen, and is tested in Node.
- `ui/worldMapPanel`: an overlay (one of those that `Overlays` keeps, one open at a time), dragged by its bar and placed by `OverlayPlacement` like the book and the settings. It draws the graph in an SVG: each line with a light that runs along it, each point with a pulse, the point of the character's zone larger, brighter and with a ring that pulses faster; the name of each point under it. When the motion is reduced (`prefers-reduced-motion`), nothing moves and the point of the character's zone stays brightest.
- The picture of the land is under the graph when the art has `ui/world-map/background`, stretched over the plane; the plane of the world is 1000 by 1000, the shape of the picture. A name stands below its point, or above when below would cover a point or a name already drawn, and is moved along to stay inside the plane.
- The button is the picture `ui/menu/world-map` in the art, beside the bag; its key, `N`, is a fixed key like `B` and `M`, and `Esc` closes the panel as it closes the others.

## The zones

| Zone | `name` | vi | en |
|---|---|---|---|
| 1 | `willow_landing` | Bến Liễu | Willow Landing |
| 2 | `bamboo_creek_hamlet` | Thôn Trúc Khê | Bamboo Creek Hamlet |
| 3 | `pottery_hamlet` | Thôn An Gốm | Pottery Hamlet |
| 4 | `wheatfield_hamlet` | Thôn Mạch Điền | Wheatfield Hamlet |
| 5 | `deer_hill_hamlet` | Thôn Lộc Sơn | Deer Hill Hamlet |
| 6 | `peach_spring_hamlet` | Thôn Đào Nguyên | Peach Spring Hamlet |
| 7 | `fish_lamp_town` | Ngư Đăng Trấn | Fish Lamp Town |
| 8 | `red_lantern_ward` | Hồng Đăng Phường | Red Lantern Ward |
| 9 | `red_furnace_town` | Xích Lô Trấn | Red Furnace Town |
| 10 | `cloud_market_street` | Phố Vân Tập | Cloud Market Street |
| 11 | `wind_horse_post_town` | Phong Mã Dịch Trấn | Wind Horse Post Town |
| 12 | `hundred_herb_town` | Bách Thảo Trấn | Hundred Herb Town |
| 13 | `willow_pond_water_court` | Liễu Trì Thủy Viện | Willow Pond Water Court |
| 14 | `tianji_pavilion` | Thiên Cơ Các | Tianji Pavilion |
| 15 | `mystic_sword_manor` | Huyền Kiếm Sơn Trang | Mystic Sword Manor |
| 16 | `star_net_observatory` | Tinh La Quan | Star Net Observatory |
| 17 | `stone_gate_mountain_path` | Thạch Môn Sơn Đạo | Stone Gate Mountain Path |
| 18 | `peach_brook_herb_garden` | Đào Khê Dược Viên | Peach Brook Herb Garden |
| 19 | `misty_marsh` | Trạch Vụ Đầm | Misty Marsh |
| 20 | `ancient_wood_grove` | Cổ Mộc U Lâm | Ancient Wood Grove |
| 21 | `black_rock_rift` | Hắc Nham Liệt Cốc | Black Rock Rift |
| 22 | `red_sand_vein` | Xích Sa Địa Mạch | Red Sand Vein |
| 23 | `white_cloud_ridge` | Bạch Vân Phong Lĩnh | White Cloud Ridge |
| 24 | `desolate_pavilion_road` | Hoang Đình Cổ Đạo | Desolate Pavilion Road |
| 25 | `jade_spring_valley` | Ngọc Tuyền Linh Cốc | Jade Spring Valley |
| 26 | `golden_leaf_forest` | Kim Diệp Thần Lâm | Golden Leaf Forest |
| 27 | `purple_star_terrace` | Tử Vi Tụ Tinh Đài | Purple Star Terrace |
| 28 | `myriad_veins_realm` | Vạn Mạch Quy Nguyên Cảnh | Myriad Veins Realm |

Zones 1 to 6 are the villages, 7 to 12 the towns, 13 to 18 the sects, 19 to 24 the spirit veins, 25 to 27 the forbidden lands and 28 the great one. The Vietnamese names are the owner's; the English ones are translations, and both change in the text of the world. A map file is named after its zone (`maps/willow-landing.json`), and so is the folder of its pictures.

## Later

- Going to another zone from the world map: a right click on a point would walk the character there through the tunnels, which needs a way across zones (the client finds the way inside one zone only). Not designed.
