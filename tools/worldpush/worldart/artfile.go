package worldart

// ArtFile is the file of the art of a world: the pictures, each with an ID that the other files say
// it by. The pictures are files, and their paths are counted from the cwd of the world.
type ArtFile struct {
	// Tilesets are the pictures of the ground: a picture cut into tiles of the same size. The
	// catalog tells each under `ground/tileset/` and its ID.
	Tilesets []Tileset `json:"tilesets"`
	// Sprites are the pictures of the things that stand on the ground. The catalog tells each
	// under `ground/sprite/` and its ID.
	Sprites []Sprite `json:"sprites"`
	// Pictures are the pictures that no map and no type names (the HUD, the characters, the
	// effects), each with an ID under one of the branches of the catalog.
	Pictures []Picture `json:"pictures"`
	// Items are the pictures of each kind of item, by the name that the configuration calls it by;
	// Skills are the icons of the skills, by their names. The catalog tells both by the numbers
	// that the server tells.
	Items  []ItemArt  `json:"items"`
	Skills []SkillArt `json:"skills"`
	// Looks are the pictures of each look that a player chooses from, by the name that the
	// configuration calls it by (`player.looks`). The catalog tells them by their numbers.
	Looks []LookArt `json:"looks"`
	// TownsfolkLooks are the pictures of each look of the townsfolk, by the name that the
	// configuration calls it by (`townsfolk.looks`). The catalog tells them by their numbers.
	TownsfolkLooks []TownsfolkLookArt `json:"townsfolkLooks"`
}

// LookArt is how a look is drawn: the ID of its portrait (the avatar), the name of the item that
// its sword is drawn for, and its outfits, one for each major realm from which the look is drawn
// in another dress.
type LookArt struct {
	Name       string      `json:"name"`
	Portrait   string      `json:"portrait"`
	WeaponItem string      `json:"weaponItem"`
	Outfits    []OutfitArt `json:"outfits"`
}

// OutfitArt is the dress of a look from a major realm on, until the next outfit: the file of its
// manifest, which says the atlas of each action and how each is played (actor.go). The path of the
// manifest is counted from the cwd of the world.
type OutfitArt struct {
	FromMajorRealm int    `json:"fromMajorRealm"`
	Manifest       string `json:"manifest"`
}

// ItemArt is how a kind of item is drawn: the ID of its icon (in the inventory and the slots) and
// of the picture of it lying on the ground.
type ItemArt struct {
	Name   string `json:"name"`
	Icon   string `json:"icon"`
	Ground string `json:"ground"`
}

// SkillArt is the ID of the icon of a skill.
type SkillArt struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// Tileset is a picture cut into tiles TileSize units wide and high, Columns of them to a row. Each
// tile has Padding pixels round it that are a copy of its own edge, so that a tile drawn at a scale
// that is not 1 does not take in the pixels of the tile that is next to it in the picture.
type Tileset struct {
	ID       string `json:"id"`
	Image    string `json:"image"`
	TileSize int    `json:"tileSize"`
	Columns  int    `json:"columns"`
	Padding  int    `json:"padding"`
}

// Sprite is a picture of a thing, with the point of it that stands on the ground, in pixels of the
// picture, from its top left corner.
type Sprite struct {
	ID      string `json:"id"`
	Image   string `json:"image"`
	AnchorX int    `json:"anchorX"`
	AnchorY int    `json:"anchorY"`
}

// Picture is a picture that the client draws by its ID: a picture drawn whole, an atlas of cells
// when Atlas is set, or a sheet of frames of any size when Frames is.
type Picture struct {
	ID     string  `json:"id"`
	Image  string  `json:"image"`
	Atlas  *Atlas  `json:"atlas,omitempty"`
	Frames []Frame `json:"frames,omitempty"`
}

// Frame is one frame of a sheet, in pixels: [x, y, width, height] of its rectangle in the picture,
// then [offsetX, offsetY], where its top left corner is drawn from the point that the frame is
// drawn at.
type Frame [6]int

// Atlas is how a picture is cut into square cells: Cell pixels wide and high, Columns of them to a
// row. A sheet of animations also says the line of the cell that the feet are on, the row of each
// view and the frames of each clip. A sheet that draws each of the sixteen facings of a character
// (Facings is 16) has a row for each, in the order of the facing (0 is east, clockwise on the
// screen), and nothing is mirrored; one that draws fewer has the row of each view in Rows, and the
// others are those views mirrored. Top is the line of the cell that its highest pixel is on, so
// that what is put over the head of a character is put over what is drawn. Scale is how large a
// cell is drawn: the size of the cell in the game over its size in pixels.
type Atlas struct {
	Cell     int             `json:"cell"`
	Columns  int             `json:"columns"`
	Baseline int             `json:"baseline,omitempty"`
	Top      int             `json:"top,omitempty"`
	Facings  int             `json:"facings,omitempty"`
	Scale    float64         `json:"scale,omitempty"`
	Rows     map[string]int  `json:"rows,omitempty"`
	Clips    map[string]Clip `json:"clips,omitempty"`
}

// Clip is an animation of a sheet: Frames cells of a row, from the column Column. FramesPerSecond
// is how fast it plays, 0 for a clip that plays by how far the character goes. Loop is false for
// a clip that plays once (`hurt`) and left out for one that goes round. The clip `run` plays
// while the server says that the character runs, and a sheet with none plays `walk` then; the
// clip `hurt` plays when the character is hit.
type Clip struct {
	Column          int     `json:"column"`
	Frames          int     `json:"frames"`
	FramesPerSecond float64 `json:"fps,omitempty"`
	Loop            *bool   `json:"loop,omitempty"`
}
