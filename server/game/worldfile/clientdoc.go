package worldfile

import (
	"encoding/json"
	"path/filepath"
	"strconv"
)

// AssetsURL is where the server gives the pictures of the art: AssetsURL followed by the path of a
// picture, counted from the cwd of the world.
const AssetsURL = "/world/assets/"

// ClientDocument is what the clients are given of the files of the world, as JSON: the art, the
// types of the static entities by their numbers (what each looks like), and the ground of each
// zone, so that the client holds none of it. A zone is told by its number, counted from 1.
type ClientDocument struct {
	Art   map[string]clientArt  `json:"art"`
	Types map[string]clientType `json:"types"`
	Zones map[string]clientZone `json:"zones"`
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
	Layers []ArtLayer `json:"layers"`
}

// ClientDocument is the document that the clients are given.
func (f *File) ClientDocument() ([]byte, error) {
	doc := ClientDocument{
		Art: map[string]clientArt{}, Types: map[string]clientType{}, Zones: map[string]clientZone{},
	}
	for _, t := range f.art.Tilesets {
		doc.Art[t.ID] = clientArt{
			Kind: "tileset", Image: assetURL(t.Image), TileSize: t.TileSize, Columns: t.Columns,
			Padding: t.Padding,
		}
	}
	for _, s := range f.art.Sprites {
		doc.Art[s.ID] = clientArt{
			Kind: "sprite", Image: assetURL(s.Image), AnchorX: s.AnchorX, AnchorY: s.AnchorY,
		}
	}
	for _, t := range f.entities.Static {
		footX, footY := t.footPoint()
		doc.Types[strconv.Itoa(int(t.ID))] = clientType{
			Name: t.Name, Sprite: t.Art, Ground: t.Ground, FootX: footX, FootY: footY,
		}
	}
	for i, m := range f.maps {
		zone := clientZone{}
		if m.Art != nil {
			zone.Layers = m.Art.Layers
		}
		doc.Zones[strconv.Itoa(i+1)] = zone
	}
	return json.Marshal(doc)
}

// footPoint is where the picture of the type stands on its rectangle, in units at its size: the
// foot that the type says, or the middle of the rectangle.
func (t StaticType) footPoint() (int32, int32) {
	if t.Foot != nil {
		return t.Foot.X, t.Foot.Y
	}
	if t.Collision.isShape() {
		return t.Collision.Width / 2, t.Collision.Depth / 2
	}
	return int32(t.Collision.WidthCells) * 8, int32(t.Collision.HeightCells) * 8
}

// assetURL is the URL of the picture at a path counted from the cwd of the world.
func assetURL(path string) string { return AssetsURL + filepath.ToSlash(path) }

// Asset is the file of the picture that a URL path (under AssetsURL) asks for, and whether the
// art has such a picture: nothing else of the cwd is given.
func (f *File) Asset(urlPath string) (string, bool) {
	for _, t := range f.art.Tilesets {
		if assetURL(t.Image) == urlPath {
			return filepath.Join(f.cwd, t.Image), true
		}
	}
	for _, s := range f.art.Sprites {
		if assetURL(s.Image) == urlPath {
			return filepath.Join(f.cwd, s.Image), true
		}
	}
	return "", false
}
