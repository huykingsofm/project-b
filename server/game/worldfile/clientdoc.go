package worldfile

import (
	"net/url"
	"path/filepath"
	"strings"
)

// AssetsURL is where the server gives the pictures of the art: AssetsURL followed by the path of a
// picture, counted from the cwd of the world.
const AssetsURL = "/world/assets/"

// ClientDocument is what the clients are given of the files of the world, as JSON: the art, the
// types of the static entities by their numbers (what each looks like), and the ground and the
// minimap of each zone, so that the client holds none of it. A zone is told by its number, counted
// from 1.
type ClientDocument struct {
	Art   map[string]clientArt  `json:"art"`
	Types map[string]clientType `json:"types"`
	Zones map[string]clientZone `json:"zones"`
	// UI is the URL of each picture that the client draws by its ID
	UI map[string]string `json:"ui"`
}

type clientArt struct {
	Kind     string `json:"kind"` // "tileset" or "sprite"
	Image    string `json:"image"`
	TileSize int    `json:"tileSize,omitempty"`
	Columns  int    `json:"columns,omitempty"`
	Padding  int    `json:"padding,omitempty"`
	AnchorX  int    `json:"anchorX,omitempty"`
	AnchorY  int    `json:"anchorY,omitempty"`
}

type clientType struct {
	Name   string `json:"name"`
	Sprite string `json:"sprite"`
	Ground bool   `json:"ground"`
	// the point of the picture that stands on the map, from the top left corner of the rectangle
	// of the entity, in units, at its size
	FootX int32 `json:"footX"`
	FootY int32 `json:"footY"`
}

type clientZone struct {
	Layers  []ArtLayer `json:"layers"`
	Minimap string     `json:"minimap,omitempty"` // the URL of the picture of the whole map
}

// assetURL is the URL of the picture at a path counted from the cwd of the world: on the server
// when the art has no base URL, else the base URL and the key that the manifest gives for the path.
func (f *File) assetURL(path string) string {
	path = filepath.ToSlash(path)
	if f.art.BaseURL == "" {
		return AssetsURL + path
	}
	segments := strings.Split(f.manifest[path], "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.TrimRight(f.art.BaseURL, "/") + "/" + strings.Join(segments, "/")
}
