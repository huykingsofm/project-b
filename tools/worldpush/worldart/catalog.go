package worldart

import "github.com/huykingsofm/project-b/tools/worldpush/worldmap"

// Catalog is everything that the client draws, as JSON: every picture by its ID, and the tables
// from the numbers that the server tells (a species, a type of static entity, a zone, a kind of
// item, a skill) to the IDs of their pictures. A zone is told by its number, counted from 1.
type Catalog struct {
	Pictures map[string]CatalogPicture `json:"pictures"`
	// Forms is the ID of the atlas of each form of each species, by its number
	// (worldfile.FormNumber).
	Forms map[string]string      `json:"forms"`
	Types map[string]CatalogType `json:"types"`
	Zones map[string]CatalogZone `json:"zones"`
	// Items are the pictures of each kind of item, by its ItemID; Skills the icon of each skill
	// that has one, by its SkillID.
	Items  map[string]ItemArt  `json:"items"`
	Skills map[string]SkillArt `json:"skills"`
	// Looks are the pictures of each look that a player chooses from, by its number from 1.
	Looks map[string]CatalogLook `json:"looks"`
	// TownsfolkLooks are the pictures of each look of the townsfolk, by its number from 1 in
	// `townsfolk.looks`.
	TownsfolkLooks map[string]CatalogLook `json:"townsfolkLooks"`
	// StartZones are the numbers of the zones, counted from 1, that a new character starts in, one
	// of which its player chooses (`player.start_zones` of the configuration).
	StartZones []int `json:"startZones"`
	// WorldMap is the point of each zone on the world map and the links between them (none for a
	// world with no world map).
	WorldMap *worldmap.WorldMap `json:"worldMap,omitempty"`
}

// CatalogPicture is a picture of the catalog: its URL and how it is drawn, as its branch says (a
// tileset, a sprite, an atlas or a sheet of frames; a picture drawn whole has its URL only).
type CatalogPicture struct {
	URL string `json:"url"`

	TileSize int `json:"tileSize,omitempty"`
	Columns  int `json:"columns,omitempty"`
	Padding  int `json:"padding,omitempty"`

	AnchorX int `json:"anchorX,omitempty"`
	AnchorY int `json:"anchorY,omitempty"`

	Atlas  *Atlas  `json:"atlas,omitempty"`
	Frames []Frame `json:"frames,omitempty"`
}

// CatalogType is how the static entities of a type are drawn: the ID of their sprite (none for a
// type that is not drawn), whether characters walk over them, and the point of the picture that
// stands on the map, from the top left corner of the rectangle of the entity, in units, at its
// size.
type CatalogType struct {
	Name   string `json:"name"`
	Sprite string `json:"sprite,omitempty"`
	Ground bool   `json:"ground"`
	FootX  int32  `json:"footX"`
	FootY  int32  `json:"footY"`
}

// CatalogZone is the ground of a zone: its layers of tiles, from the lowest, the ID of the picture
// of its whole map (none for a map with none), and the IDs of the pictures that its ground is drawn
// with (the tilesets of its layers and the sprites of the types that its map places), sorted, which
// a client loads when it goes to the zone.
type CatalogZone struct {
	Layers   []CatalogLayer `json:"layers"`
	Minimap  string         `json:"minimap,omitempty"`
	Pictures []string       `json:"pictures"`
}

// CatalogLayer is a layer of the ground: the ID of its tileset, and its cells as [x, y, the number
// of the tile in the tileset].
type CatalogLayer struct {
	Name    string   `json:"name"`
	Tileset string   `json:"tileset"`
	Cells   [][3]int `json:"cells"`
}
