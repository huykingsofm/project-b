package worldfile

// ArtFile is the file of the art of the worlds: the pictures, each with an ID that the other files
// say it by. It is for the clients, and the server only checks that the pictures are there and
// tells them where; the pictures are files, and their paths are counted from the cwd of the world.
//
// The pictures are given by the server from the disk, or, when BaseURL is set, by a store that the
// clients are told the address of: the URL of a picture is then BaseURL followed by the key that
// the manifest gives for its path.
type ArtFile struct {
	// BaseURL is the address that the pictures are served from (a CDN in front of a store), with
	// http or https, or nothing when the server gives the pictures from its disk. With it set, the
	// manifest is needed and holds a key for every picture that the world names.
	BaseURL string `json:"baseUrl"`
	// Manifest is the path of the file that says, for the path of each picture, the key that it has
	// in the store: one JSON object, from a path to a key. It is written by the tool that puts the
	// pictures in the store, and read only when BaseURL is set.
	Manifest string `json:"manifest"`
	// Tilesets are the pictures of the ground: a picture cut into tiles of the same size.
	Tilesets []Tileset `json:"tilesets"`
	// Sprites are the pictures of the things that stand on the ground.
	Sprites []Sprite `json:"sprites"`
	// UI are the pictures that the client draws by their ID and no map or entity names: the
	// bodies of the characters, the gear, the mist, the HUD and the cursor.
	UI []UIPicture `json:"ui"`
}

// UIPicture is a picture that the client asks for by its ID.
type UIPicture struct {
	ID    string `json:"id"`
	Image string `json:"image"`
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
