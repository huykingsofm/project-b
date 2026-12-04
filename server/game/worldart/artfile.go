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

// Picture is a picture that the client draws by its ID: a picture drawn whole, or an atlas of cells
// when Atlas is set.
type Picture struct {
	ID    string `json:"id"`
	Image string `json:"image"`
	Atlas *Atlas `json:"atlas,omitempty"`
}

// Atlas is how a picture is cut into square cells: Cell pixels wide and high, Columns of them to a
// row. A sheet of animations also says the line of the cell that the feet are on, the row of each
// view and the frames of each clip.
type Atlas struct {
	Cell     int             `json:"cell"`
	Columns  int             `json:"columns"`
	Baseline int             `json:"baseline,omitempty"`
	Rows     map[string]int  `json:"rows,omitempty"`
	Clips    map[string]Clip `json:"clips,omitempty"`
}

// Clip is an animation of a sheet: Frames cells of a row, from the column Column.
type Clip struct {
	Column int `json:"column"`
	Frames int `json:"frames"`
}
