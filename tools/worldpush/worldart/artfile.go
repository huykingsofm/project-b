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
}

// LookArt is how a look is drawn: the ID of its portrait (the avatar, which shows its head), and
// its body for each major realm from 0, a cell of the atlas `character/human/body/<view>`; a realm
// past the last takes the last.
type LookArt struct {
	Name     string     `json:"name"`
	Portrait string     `json:"portrait"`
	Bodies   []BodyCell `json:"bodies"`
}

// BodyCell is a cell of the atlas of the bodies, by its row and its column from 0.
type BodyCell struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

// ItemArt is how a kind of item is drawn: the ID of its icon (in the inventory and the slots) and
// of the picture of it lying on the ground, and, for an item that changes the look, its cell in
// the atlas `character/human/gear`.
type ItemArt struct {
	Name     string `json:"name"`
	Icon     string `json:"icon"`
	Ground   string `json:"ground"`
	GearCell *int   `json:"gearCell,omitempty"`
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
// is how fast it plays, 0 for a clip that plays by how far the character goes. The clip `run` plays
// while the server says that the character runs, and a sheet with none plays `walk` then.
type Clip struct {
	Column          int `json:"column"`
	Frames          int `json:"frames"`
	FramesPerSecond int `json:"fps,omitempty"`
}
