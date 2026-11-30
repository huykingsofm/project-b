package worldfile

// ArtFile is the file of the art of the worlds: the pictures, each with an ID that the other files
// say it by. It is for the clients, and the server only checks that the pictures are there and
// tells them where; the pictures are files, and their paths are counted from the cwd of the world.
type ArtFile struct {
	// Tilesets are the pictures of the ground: a picture cut into tiles of the same size.
	Tilesets []Tileset `json:"tilesets"`
	// Sprites are the pictures of the things that stand on the ground.
	Sprites []Sprite `json:"sprites"`
}

// Tileset is a picture cut into tiles TileSize units wide and high, Columns of them to a row.
type Tileset struct {
	ID       string `json:"id"`
	Image    string `json:"image"`
	TileSize int    `json:"tileSize"`
	Columns  int    `json:"columns"`
}

// Sprite is a picture of a thing, with the point of it that stands on the ground, in pixels of the
// picture, from its top left corner.
type Sprite struct {
	ID      string `json:"id"`
	Image   string `json:"image"`
	AnchorX int    `json:"anchorX"`
	AnchorY int    `json:"anchorY"`
}
